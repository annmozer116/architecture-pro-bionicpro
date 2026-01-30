from datetime import datetime, timedelta
from airflow import DAG
from airflow.operators.python import PythonOperator
from airflow.operators.bash import BashOperator
from airflow.operators.empty import EmptyOperator
from airflow.providers.postgres.operators.postgres import PostgresOperator
from airflow.utils.task_group import TaskGroup
import pandas as pd
from airflow.providers.postgres.hooks.postgres import PostgresHook
import clickhouse_connect

# Импорт кастомных операторов
import sys
sys.path.insert(0, '/opt/airflow/dags/operators')
from operators.postgres_to_clickhouse import PostgresToClickHouseOperator
from operators.dq import DataQualityOperator

def setup_clickhouse(create_db_sql):
    try: 
        client = clickhouse_connect.get_client(
            host='clickhouse', 
            port=8123, 
            username='admin', 
            password='admin',
            database='analytics')
        client.command(create_db_sql)
    except Exception as err:
        print(err) 
        raise err
    return client

def extract_crm_data(sql):
    try:
        hook = PostgresHook(postgres_conn_id='crm_telemetry')
        df = hook.get_pandas_df(sql)
        
    except Exception as err:
        print(err) 
        raise err
    return df

def extract_telemetry_data(sql):
    try:
        hook = PostgresHook(postgres_conn_id='crm_telemetry')
        df = hook.get_pandas_df(sql)
    except Exception as err:
        print(err) 
        raise err
    return df


# Функции для трансформации данных
def transform_crm_data(df, context):
    """Трансформация данных CRM"""
    # Очистка данных
    df['customer_name'] = df['customer_name'].str.strip()
    df['customer_email'] = df['customer_email'].str.lower().str.strip()
    
    # Преобразование дат
    date_columns = ['registration_date', 'installation_date', 'warranty_until']
    for col in date_columns:
        if col in df.columns:
            df[col] = pd.to_datetime(df[col])
    
    return df


def transform_telemetry_data(df, context):
    """Трансформация данных телеметрии"""
    # Вычисление активных часов
    if 'first_event_time' in df.columns and 'last_event_time' in df.columns:
        df['active_hours'] = (
            pd.to_datetime(df['last_event_time']) - 
            pd.to_datetime(df['first_event_time'])
        ).dt.total_seconds() / 3600
    
    # Флаг активности
    df['is_active'] = df['total_events'].apply(lambda x: 1 if x > 0 else 0)
    
    return df

def merge_crm_telemetry(crm_df, telemetry_df):
    """Объединение CRM и телеметрии"""
    merged_df = pd.merge(
        crm_df,
        telemetry_df,
        left_on='prosthesis_id',
        right_on='prosthesis_id',
        how='left'
    )
    
    # Заполнение пропусков
    telemetry_columns = [
        'temperature_avg', 'pressure_avg', 'battery_avg',
        'total_events', 'active_hours'
    ]
    
    for col in telemetry_columns:
        if col in merged_df.columns:
            merged_df[col] = merged_df[col].fillna(0)
    
    return merged_df

def load_to_clickhouse(client, df):
    client.insert_df(df)
    print("Успешно загружено")


# Конфигурация DAG
default_args = {
    'owner': 'airflow',
    'depends_on_past': False,
    'start_date': datetime(2024, 1, 1),
    'email_on_failure': True,
    'email_on_retry': False,
    'retries': 2,
    'retry_delay': timedelta(minutes=5),
    'execution_timeout': timedelta(hours=2),
}

dag = DAG(
    'etl_crm_telemetry_pipeline',
    default_args=default_args,
    description='ETL пайплайн для объединения CRM и телеметрии',
    schedule_interval='0 2 * * *',  # Ежедневно в 02:00
    catchup=False,
    max_active_runs=1,
    tags=['etl', 'crm', 'telemetry', 'clickhouse'],
)

# Открываем SQL файлы
with open('/opt/airflow/dags/sql/extract_crm.sql', 'r') as f:
    extract_crm_sql = f.read()

with open('/opt/airflow/dags/sql/extract_telemetry.sql', 'r') as f:
    extract_telemetry_sql = f.read()

with open('/opt/airflow/dags/sql/create_clickhouse_table.sql', 'r') as f:
    create_clickhouse_table_sql = f.read()

# Начало пайплайна
start = EmptyOperator(task_id='start', dag=dag)

# Извлечение CRM данных
extract_crm = PythonOperator(
    task_id="extract_crm",
    python_callable=extract_crm_data(extract_crm_sql),
    dag=dag
)
 
# Извлечение телеметрии
extract_telemetry = PythonOperator(
    task_id="extract_telemetry",
    python_callable=extract_telemetry_data(extract_telemetry_sql),
    dag=dag
)

# Создание таблицы в ClickHouse (если не существует)
create_mart_table = PythonOperator(
    task_id="create_mart_table",
    python_callable=setup_clickhouse(create_clickhouse_table_sql),
    dag=dag
)

merge_data = PythonOperator(
    task_id="merge_data",
    python_callable=merge_crm_telemetry(),
    dag=dag
)



# Объединение данных в ClickHouse
merge_data = ClickHouseOperator(
    task_id='merge_crm_telemetry_data',
    clickhouse_conn_id='clickhouse_olap',
    sql="""
    INSERT INTO customer_telemetry_mart
    SELECT 
        COALESCE(t.event_date, DATE_TRUNC('day', CURRENT_TIMESTAMP)) as event_date,
        c.customer_id,
        c.customer_name,
        c.customer_email,
        c.customer_phone,
        c.registration_date,
        COALESCE(t.prosthesis_id, c.prosthesis_id) as prosthesis_id,
        c.prosthesis_model,
        c.serial_number,
        c.installation_date,
        c.warranty_until,
        t.temperature_avg,
        t.temperature_min,
        t.temperature_max,
        t.temperature_count,
        t.pressure_avg,
        t.pressure_min,
        t.pressure_max,
        t.pressure_count,
        t.battery_avg,
        t.battery_min,
        t.battery_max,
        t.battery_count,
        COALESCE(t.total_events, 0) as total_events,
        t.first_event_time,
        t.last_event_time,
        COALESCE(t.active_hours, 0) as active_hours,
        CASE WHEN COALESCE(t.total_events, 0) > 0 THEN 1 ELSE 0 END as is_active,
        NOW() as etl_processed_at,
        '{{ run_id }}' as etl_batch_id
    FROM staging_crm_data c
    LEFT JOIN staging_telemetry_data t 
        ON c.prosthesis_id = t.prosthesis_id
        AND t.event_date = DATE_TRUNC('day', CURRENT_TIMESTAMP - INTERVAL '1 day')
    WHERE c.extraction_date = DATE_TRUNC('day', CURRENT_TIMESTAMP)
    """,
    dag=dag,
)

# Проверка качества данных
data_quality_checks = DataQualityOperator(
    task_id='run_data_quality_checks',
    postgres_conn_id='crm_telemetry',
    clickhouse_conn_id='clickhouse_olap',
    quality_checks=[
        {
            'name': 'Проверка наличия данных CRM',
            'type': 'postgres',
            'sql': "SELECT COUNT(*) FROM crm.customers WHERE id IS NOT NULL",
            'expected_result': (0,)
        },
        {
            'name': 'Проверка наличия данных телеметрии',
            'type': 'postgres',
            'sql': """
                SELECT COUNT(*) FROM telemetry.telemetry_events 
                WHERE timestamp >= CURRENT_TIMESTAMP - INTERVAL '24 hours'
            """,
            'expected_result': (0,)
        },
        {
            'name': 'Проверка загрузки в витрину',
            'type': 'clickhouse',
            'sql': """
                SELECT COUNT(*) FROM customer_telemetry_mart 
                WHERE event_date = DATE_TRUNC('day', CURRENT_TIMESTAMP - INTERVAL '1 day')
            """,
        },
        {
            'name': 'Проверка целостности данных',
            'type': 'clickhouse',
            'sql': """
                SELECT 
                    COUNT(DISTINCT customer_id) as unique_customers,
                    COUNT(DISTINCT prosthesis_id) as unique_prostheses,
                    SUM(total_events) as total_events
                FROM customer_telemetry_mart 
                WHERE event_date = DATE_TRUNC('day', CURRENT_TIMESTAMP - INTERVAL '1 day')
            """,
        }
    ],
    dag=dag,
)

# Очистка временных данных
cleanup_staging = ClickHouseOperator(
    task_id='cleanup_staging_tables',
    clickhouse_conn_id='clickhouse_olap',
    sql="""
    DROP TABLE IF EXISTS staging_crm_data;
    DROP TABLE IF EXISTS staging_telemetry_data;
    """,
    dag=dag,
)

# Отправка уведомления об успехе
send_success_notification = BashOperator(
    task_id='send_success_notification',
    bash_command='echo "ETL пайплайн успешно завершен: {{ ds }}"',
    dag=dag,
)

# Конец пайплайна
end = EmptyOperator(task_id='end', dag=dag)

# Определение порядка выполнения
start >> extract_group >> create_mart_table >> merge_data
merge_data >> data_quality_checks >> cleanup_staging
cleanup_staging >> send_success_notification >> end