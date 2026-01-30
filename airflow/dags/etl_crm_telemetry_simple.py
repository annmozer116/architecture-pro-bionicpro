from datetime import datetime, timedelta
from airflow import DAG
from airflow.operators.python import PythonOperator
from airflow.operators.empty import EmptyOperator
from airflow.providers.postgres.hooks.postgres import PostgresHook
import pandas as pd
import logging

default_args = {
    'owner': 'airflow',
    'depends_on_past': False,
    'start_date': datetime(2024, 1, 1),
    'retries': 1,
    'retry_delay': timedelta(minutes=5),
}

def extract_and_transform(**context):
    """Извлечение и трансформация данных"""
    
    # Подключение к PostgreSQL
    pg_hook = PostgresHook(postgres_conn_id='crm_telemetry')
    
    # Извлечение CRM данных
    crm_query = """
    SELECT 
        c.id as customer_id,
        c.name as customer_name,
        c.email as customer_email,
        p.id as prosthesis_id,
        p.model as prosthesis_model,
        p.installation_date
    FROM crm.customers c
    LEFT JOIN crm.prostheses p ON c.id = p.customer_id
    """
    
    crm_df = pg_hook.get_pandas_df(crm_query)
    logging.info(f"Извлечено {len(crm_df)} записей CRM")
    
    # Извлечение телеметрии
    telemetry_query = """
    SELECT 
        prosthesis_id,
        COUNT(*) as event_count,
        AVG(value) as avg_value,
        DATE_TRUNC('day', timestamp) as event_date
    FROM telemetry.telemetry_events
    WHERE timestamp >= CURRENT_TIMESTAMP - INTERVAL '48 hours'
    GROUP BY prosthesis_id, DATE_TRUNC('day', timestamp)
    """
    
    telemetry_df = pg_hook.get_pandas_df(telemetry_query)
    logging.info(f"Извлечено {len(telemetry_df)} агрегированных записей телеметрии")
    
    # Объединение данных
    merged_df = pd.merge(
        crm_df,
        telemetry_df,
        on='prosthesis_id',
        how='left'
    )
    
    # Сохранение результата
    output_path = f"/tmp/crm_telemetry_{context['ds']}.csv"
    merged_df.to_csv(output_path, index=False)
    
    logging.info(f"Данные сохранены в {output_path}")
    
    # Можно также сохранить в БД
    merged_df.to_sql('crm_telemetry_mart', pg_hook.get_sqlalchemy_engine(), 
                     if_exists='append', index=False)
    
    return output_path

def validate_data(**context):
    """Валидация данных"""
    ti = context['ti']
    file_path = ti.xcom_pull(task_ids='extract_and_transform')
    
    df = pd.read_csv(file_path)
    
    # Проверки
    checks = [
        ('Количество записей', len(df) > 0),
        ('Пропущенные значения', df['customer_id'].notnull().all()),
        ('Корректность email', df['customer_email'].str.contains('@').all()),
    ]
    
    for check_name, check_result in checks:
        if not check_result:
            raise ValueError(f"Проверка не пройдена: {check_name}")
    
    logging.info("Все проверки пройдены успешно")
    
    # Статистика
    stats = {
        'total_records': len(df),
        'unique_customers': df['customer_id'].nunique(),
        'unique_prostheses': df['prosthesis_id'].nunique(),
        'avg_events': df['event_count'].mean() if 'event_count' in df.columns else 0,
    }
    
    logging.info(f"Статистика: {stats}")
    return stats

with DAG(
    'simple_crm_telemetry_etl',
    default_args=default_args,
    schedule_interval='@daily',
    catchup=False,
    tags=['simple_etl'],
) as dag:
    
    start = EmptyOperator(task_id='start')
    
    etl_task = PythonOperator(
        task_id='extract_and_transform',
        python_callable=extract_and_transform,
    )
    
    validate_task = PythonOperator(
        task_id='validate_data',
        python_callable=validate_data,
    )
    
    end = EmptyOperator(task_id='end')
    
    start >> etl_task >> validate_task >> end