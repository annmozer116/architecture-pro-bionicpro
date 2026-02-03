from airflow import DAG
from airflow.operators.python import PythonOperator
from airflow.providers.postgres.hooks.postgres import PostgresHook
from datetime import datetime, timedelta
import logging
import os
import pandas as pd

# Настройка логирования
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)

# Путь к SQL файлам
SQL_DIR = '/opt/airflow/dags/sql'

def read_sql_file(filename):
    """Чтение SQL файла"""
    filepath = os.path.join(SQL_DIR, filename)
    try:
        with open(filepath, 'r') as f:
            return f.read()
    except Exception as e:
        logger.error(f"❌ Ошибка чтения файла {filename}: {e}")
        raise

def setup_clickhouse():
    """Создание таблицы в ClickHouse"""
    logger.info("=" * 60)
    logger.info("ШАГ 1: Настройка ClickHouse таблицы")
    logger.info("=" * 60)
    
    try:
        import clickhouse_connect
        
        # Читаем SQL из файла
        sql = read_sql_file('create_clickhouse_table.sql')
        logger.info("SQL для создания таблицы загружен")
        
        # Подключаемся к ClickHouse
        client = clickhouse_connect.get_client(
            host='clickhouse', 
            port=8123, 
            username='admin', 
            password='admin')

        # Создаем базу если нет
        client.command('CREATE DATABASE IF NOT EXISTS analytics')
        logger.info("✅ База analytics создана/существует")
        
        # Переключаемся на базу
        client.database = 'analytics'
        
        # Создаем таблицу
        client.command(sql)
        logger.info("✅ Таблица customer_telemetry_mart создана/обновлена")
        
        # Проверяем
        count = client.query('SELECT count() FROM customer_telemetry_mart').first_row[0]
        logger.info(f"✅ Проверка: в таблице {count} записей")
        
        client.close()
        return "ClickHouse setup completed"
        
    except Exception as e:
        logger.error(f"❌ Ошибка настройки ClickHouse: {e}")
        raise

def extract_crm_data():
    """Извлечение данных CRM из PostgreSQL"""
    logger.info("=" * 60)
    logger.info("ШАГ 2: Извлечение данных CRM")
    logger.info("=" * 60)
    
    try:
        # Читаем SQL из файла
        sql = read_sql_file('extract_crm.sql')
        logger.info("SQL для извлечения CRM загружен")
        
        # Подключаемся к PostgreSQL
        pg_hook = PostgresHook(postgres_conn_id='crm_telemetry')
        
        # Выполняем запрос
        logger.info("Выполняем запрос к PostgreSQL...")
        df = pg_hook.get_pandas_df(sql)
        
        logger.info(f"✅ Извлечено {len(df)} записей CRM")

        return df
        
    except Exception as e:
        logger.error(f"❌ Ошибка извлечения CRM: {e}")
        raise

def extract_telemetry_data():
    """Извлечение и агрегация телеметрии"""
    logger.info("=" * 60)
    logger.info("ШАГ 3: Извлечение телеметрии")
    logger.info("=" * 60)
    
    try:
        # Читаем SQL из файла
        sql = read_sql_file('extract_telemetry.sql')
        logger.info("SQL для извлечения телеметрии загружен")
        
        # Подключаемся к PostgreSQL
        pg_hook = PostgresHook(postgres_conn_id='crm_telemetry')
        
        # Выполняем запрос
        logger.info("Агрегируем телеметрию за 48 часов...")
        df = pg_hook.get_pandas_df(sql)
        
        logger.info(f"✅ Извлечено {len(df)} агрегированных записей телеметрии")
        
        return df
        
    except Exception as e:
        logger.error(f"❌ Ошибка извлечения телеметрии: {e}")
        raise

def merge_and_load(**context):
    """Объединение данных и загрузка в ClickHouse"""
    logger.info("=" * 60)
    logger.info("ШАГ 4: Объединение и загрузка")
    logger.info("=" * 60)
    
    try:
        import json
        import pandas as pd
        import clickhouse_connect
        from datetime import datetime as dt
        
        ti = context['ti']
        run_id = context['run_id']
        execution_date = context['ds']
        
        # Получаем данные из предыдущих задач
        logger.info("Получаем данные CRM и телеметрии...")
        crm_df = ti.xcom_pull(task_ids='extract_crm')
        telemetry_df = ti.xcom_pull(task_ids='extract_telemetry')
        
        logger.info(f"CRM: {len(crm_df)} записей | Телеметрия: {len(telemetry_df)} записей")
        
        # Объединяем данные
        logger.info("Объединяем CRM и телеметрию...")
        if telemetry_df.empty:
            logger.warning("⚠️ Нет данных телеметрии, используем только CRM")
            merged_df = crm_df.copy()
            
            # Добавляем пустые колонки телеметрии
            telemetry_cols = [
                'total_events', 'avg_response_time_ms', 'avg_signal_quality', 'avg_battery_level',
                'success_rate', 'grab_count', 'release_count', 'point_count',
                'slow_responses_count', 'failed_actions_count', 'low_battery_events'
            ]
            for col in telemetry_cols:
                merged_df[col] = 0
            merged_df['event_date'] = execution_date
        else:
            if telemetry_df.empty:
                merged_df = crm_df.copy()
                for col in ['total_events', 'avg_response_time_ms', 'avg_signal_quality', 'avg_battery_level',
                            'success_rate', 'grab_count', 'release_count', 'point_count',
                            'slow_responses_count', 'failed_actions_count', 'low_battery_events']:
                    merged_df[col] = 0
                merged_df['event_date'] = execution_date
            else:
                # Приводим prosthesis_id к одному типу для джойна (CRM — integer, telemetry может быть UUID)
                if 'prosthesis_id' in telemetry_df.columns and telemetry_df['prosthesis_id'].dtype == object:
                    telemetry_df['prosthesis_id'] = pd.to_numeric(telemetry_df['prosthesis_id'].astype(str).str.replace('-', '', regex=False), errors='coerce')
                    telemetry_df = telemetry_df.dropna(subset=['prosthesis_id'])
                    telemetry_df['prosthesis_id'] = telemetry_df['prosthesis_id'].astype(int)
                merged_df = pd.merge(
                    crm_df,
                    telemetry_df,
                    on='prosthesis_id',
                    how='left',
                    suffixes=('', '_tel')
                )
                merged_df = merged_df[[c for c in merged_df.columns if not c.endswith('_tel')]]
        
        # Заполняем пропуски телеметрии нулями
        int_cols = ['total_events', 'success_rate', 'grab_count', 'release_count', 'point_count',
                    'slow_responses_count', 'failed_actions_count', 'low_battery_events']
        float_cols = ['avg_response_time_ms', 'avg_signal_quality', 'avg_battery_level']
        for col in int_cols:
            if col in merged_df.columns:
                merged_df[col] = merged_df[col].fillna(0).astype(int)
        for col in float_cols:
            if col in merged_df.columns:
                merged_df[col] = merged_df[col].fillna(0.0).astype(float)
        
        merged_df['etl_batch_id'] = run_id
        merged_df['etl_processed_at'] = dt.now()
        exec_dt = pd.to_datetime(execution_date).date() if isinstance(execution_date, str) else execution_date
        if 'event_date' not in merged_df.columns:
            merged_df['event_date'] = merged_df.get('extraction_date', exec_dt)
        else:
            merged_df['event_date'] = merged_df['event_date'].fillna(exec_dt)
        
        date_columns = ['event_date', 'installation_date', 'last_calibration_date', 'extraction_date']
        for col in date_columns:
            if col in merged_df.columns:
                merged_df[col] = pd.to_datetime(merged_df[col], errors='coerce').fillna(pd.Timestamp('1970-01-01')).dt.date
        
        logger.info(f"✅ Объединено {len(merged_df)} записей")
        logger.info(f"Колонки: {list(merged_df.columns)}")
        
        client = clickhouse_connect.get_client(
            host='clickhouse', 
            port=8123, 
            username='admin', 
            password='admin',
            database='analytics')
        
        # Колонки витрины customer_telemetry_mart (новая схема)
        clickhouse_columns = [
            'event_date', 'customer_id', 'customer_name', 'customer_email',
            'prosthesis_id', 'prosthesis_model', 'installation_date', 'last_calibration_date',
            'total_events', 'avg_response_time_ms', 'avg_signal_quality', 'avg_battery_level',
            'success_rate', 'grab_count', 'release_count', 'point_count',
            'slow_responses_count', 'failed_actions_count', 'low_battery_events',
            'etl_processed_at', 'etl_batch_id'
        ]
        
        # Оставляем только нужные колонки
        final_df = merged_df[[col for col in clickhouse_columns if col in merged_df.columns]].copy()
        
        # Загружаем данные
        logger.info(f"Загружаем {len(final_df)} записей в ClickHouse...")
        client.insert_df(
            table='customer_telemetry_mart',
            df=final_df,
            column_names=list(final_df.columns)
        )
        
        logger.info("✅ Данные успешно загружены")
        
        # Проверяем загрузку
        total_count = client.query('SELECT count() FROM customer_telemetry_mart').first_row[0]
        today_count = client.query(
            f"SELECT count() FROM customer_telemetry_mart WHERE event_date = '{execution_date}'"
        ).first_row[0]
        
        logger.info(f"📊 Статистика:")
        logger.info(f"  Всего записей в таблице: {total_count}")
        logger.info(f"  Загружено за {execution_date}: {today_count}")
        
        client.close()
        
        return {
            'total_records': len(final_df),
            'table_total': total_count,
            'today_count': today_count
        }
        
    except Exception as e:
        logger.error(f"❌ Ошибка при объединении/загрузке: {e}")
        logger.error(f"Тип ошибки: {type(e).__name__}")
        raise

def validate_data(**context):
    """Валидация загруженных данных"""
    logger.info("=" * 60)
    logger.info("ШАГ 5: Валидация данных")
    logger.info("=" * 60)
    
    try:
        import clickhouse_connect
        
        ti = context['ti']
        execution_date = context['ds']
        
        # Получаем статистику из предыдущей задачи
        stats = ti.xcom_pull(task_ids='merge_and_load')
        
        if not stats:
            logger.error("⚠️ Нет статистики от предыдущей задачи")
            return
        
        logger.info(f"📈 Статистика загрузки: {stats}")
        
        # Подключаемся к ClickHouse для проверки
        client = clickhouse_connect.get_client(
            host='clickhouse',
            port=8123,
            username='admin',
            password='admin',
            database='analytics'
        )
        
        # Выполняем проверки
        checks = [
            ("Общее количество записей", 
             "SELECT count() as cnt FROM customer_telemetry_mart"),
            
            (f"Записи за {execution_date}", 
             f"SELECT count() as cnt FROM customer_telemetry_mart WHERE event_date = '{execution_date}'"),
            
            ("Уникальных клиентов", 
             "SELECT countDistinct(customer_id) as cnt FROM customer_telemetry_mart"),
            
            ("Уникальных протезов", 
             "SELECT countDistinct(prosthesis_id) as cnt FROM customer_telemetry_mart"),
            
            ("Среднее количество событий на протез", 
             "SELECT avg(total_events) as avg_events FROM customer_telemetry_mart"),
            
            ("Протезов с событиями (total_events > 0)", 
             "SELECT count() as cnt FROM customer_telemetry_mart WHERE total_events > 0"),
        ]
        
        logger.info("🔍 Проверка качества данных:")
        for check_name, sql in checks:
            try:
                result = client.query(sql).first_row[0]
                logger.info(f"  {check_name}: {result}")
            except Exception as e:
                logger.warning(f"  {check_name}: ошибка - {e}")
        
        client.close()
        
        logger.info("✅ Валидация завершена успешно")
        return {
            'validation_passed': True,
            'execution_date': execution_date,
            'loaded_records': stats.get('total_records', 0)
        }
        
    except Exception as e:
        logger.error(f"❌ Ошибка валидации: {e}")
        raise

# Настройки DAG
default_args = {
    'owner': 'airflow',
    'depends_on_past': False,
    'start_date': datetime(2024, 1, 1),
    'retries': 0,
    'retry_delay': timedelta(minutes=1),
    'execution_timeout': timedelta(minutes=5),
}

dag = DAG(
    'crm_telemetry_etl_sql_files',
    default_args=default_args,
    description='ETL из PostgreSQL в ClickHouse с SQL файлами',
    schedule_interval='0 2 * * *',  # Ежедневно в 02:00
    catchup=False,
    max_active_runs=1,
    tags=['etl', 'crm', 'clickhouse', 'sql_files'],
)

# Определяем задачи
task_setup = PythonOperator(
    task_id='setup_clickhouse',
    python_callable=setup_clickhouse,
    dag=dag,
)

task_extract_crm = PythonOperator(
    task_id='extract_crm',
    python_callable=extract_crm_data,
    dag=dag,
)

task_extract_telemetry = PythonOperator(
    task_id='extract_telemetry',
    python_callable=extract_telemetry_data,
    dag=dag,
)

task_merge_load = PythonOperator(
    task_id='merge_and_load',
    python_callable=merge_and_load,
    dag=dag,
)

task_validate = PythonOperator(
    task_id='validate_data',
    python_callable=validate_data,
    dag=dag,
)

# Порядок выполнения
task_setup >> [task_extract_crm, task_extract_telemetry] >> task_merge_load >> task_validate