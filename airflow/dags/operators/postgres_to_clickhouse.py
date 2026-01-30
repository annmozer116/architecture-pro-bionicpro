from airflow.models import BaseOperator
from airflow.providers.postgres.hooks.postgres import PostgresHook
from airflow.utils.decorators import apply_defaults
import pandas as pd
import logging
import clickhouse_connect

class PostgresToClickHouseOperator(BaseOperator):
    """
    Кастомный оператор для переноса данных из PostgreSQL в ClickHouse
    """
    
    @apply_defaults
    def __init__(
        self,
        postgres_conn_id,
        extract_sql,
        clickhouse_table,
        transform_func=None,
        batch_size=10000,
        *args, **kwargs
    ):
        super().__init__(*args, **kwargs)
        self.postgres_conn_id = postgres_conn_id
        self.extract_sql = extract_sql
        self.clickhouse_table = clickhouse_table
        self.transform_func = transform_func
        self.batch_size = batch_size
        self.ClickClient = clickhouse_connect.get_client(
            host='clickhouse', 
            port=8123, 
            username='admin', 
            password='admin',
            database='analytics')
        
    def execute(self, context):
        self.log.info(f"Начинаем ETL процесс из PostgreSQL в {self.clickhouse_table}")
        
        # 1. Извлечение данных из PostgreSQL
        self.log.info("Извлечение данных из PostgreSQL...")
        pg_hook = PostgresHook(postgres_conn_id=self.postgres_conn_id)
        
        try:
            df = pg_hook.get_pandas_df(self.extract_sql)
            self.log.info(f"Извлечено {len(df)} записей")
            
            if df.empty:
                self.log.warning("Нет данных для обработки")
                return 0
                
        except Exception as e:
            self.log.error(f"Ошибка при извлечении данных: {str(e)}")
            raise
        
        # 2. Трансформация данных (если задана функция)
        if self.transform_func:
            self.log.info("Трансформация данных...")
            try:
                df = self.transform_func(df, context)
            except Exception as e:
                self.log.error(f"Ошибка при трансформации: {str(e)}")
                raise
        
        # 3. Загрузка в ClickHouse
        self.log.info(f"Загрузка данных в ClickHouse таблицу {self.clickhouse_table}...")
        
        try:
            # Добавляем метаданные ETL
            df['etl_processed_at'] = pd.Timestamp.now()
            df['etl_batch_id'] = context.get('run_id', 'manual_run')
            
            # Преобразуем даты для ClickHouse
            date_columns = df.select_dtypes(include=['datetime64[ns]']).columns
            for col in date_columns:
                df[col] = df[col].dt.strftime('%Y-%m-%d %H:%M:%S')
            
            # Загружаем батчами
            rows_loaded = 0
            ch_hook = self.ClickClient
            for i in range(0, len(df), self.batch_size):
                batch = df.iloc[i:i + self.batch_size]
                
                # Конвертируем в список словарей для ClickHouse
                records = batch.to_dict('records')
                
                # Загружаем батч
                ch_hook.insert_df(
                    self.clickhouse_table,
                    batch
                )
                
                
                rows_loaded += len(batch)
                self.log.info(f"Загружено {rows_loaded}/{len(df)} записей")
            
            self.log.info(f"Успешно загружено {rows_loaded} записей в ClickHouse")
            return rows_loaded
            
        except Exception as e:
            self.log.error(f"Ошибка при загрузке в ClickHouse: {str(e)}")
            raise