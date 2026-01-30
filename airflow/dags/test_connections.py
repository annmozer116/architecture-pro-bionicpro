from airflow import DAG
from airflow.operators.python import PythonOperator
import requests
from datetime import datetime

def test_postgres_connection():
    from airflow.providers.postgres.hooks.postgres import PostgresHook
    hook = PostgresHook(postgres_conn_id='crm_telemetry')
    conn = hook.get_conn()
    print("PostgreSQL подключение успешно")

def test_clickhouse_http_connection():
    try: 
        import requests
            
        response = requests.post(
                "http://clickhouse:8123/",
                data="SELECT version() FORMAT JSON",
                params={'user': 'admin', 'password': 'admin'},
                timeout=10
        )
        if response.status_code == 200:
            import json
            result = json.loads(response.text)
            print(f"✅ ClickHouse доступен через HTTP API")
            print(f"   Версия: {result['data'][0]['version()']}")
            return "ClickHouse HTTP API successful"
        else:
            print(f"❌ HTTP ошибка: {response.status_code} - {response.text}")
            raise
    except Exception as err:
        print(err)

def test_clickhouse_connection():
    try: 
        import clickhouse_connect
        client = clickhouse_connect.get_client(
            host='clickhouse', 
            port=8123, 
            username='admin', 
            password='admin',
            database='analytics')
        
        result = client.command("SELECT 1 as test")
        print(f"ClickHouse подключение успешно: {result}")
    except Exception as err:
        print(err)
    

with DAG(
    'test_connections',
    start_date=datetime(2024, 1, 1),
    schedule_interval=None,
    catchup=False,
) as dag:
    
    test_pg = PythonOperator(
        task_id='test_postgres',
        python_callable=test_postgres_connection,
    )
    
    test_ch = PythonOperator(
        task_id='test_clickhouse',
        python_callable=test_clickhouse_connection,
    )
    
    test_pg >> test_ch