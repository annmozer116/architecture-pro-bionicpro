```
docker-compose up
```

Web Server: http://localhost:8090/home
User: admin
Pass: admin

Подключаем Airflow к PostgreSQL — заходим в Admin→ Connections.


docker exec airflow-webserver airflow connections add 'crm_telemetry' \
    --conn-type 'postgres' \
    --conn-host 'postgres-main' \
    --conn-schema 'postgres' \
    --conn-login 'postgres' \
    --conn-password 'postgres123' \
    --conn-port '5432'

# Создайте подключение
docker exec airflow-webserver airflow connections add 'clickhouse_olap' \
    --conn-type 'http' \
    --conn-host 'clickhouse' \
    --conn-login 'admin' \
    --conn-password 'admin' \
    --conn-port '8123' \
    --conn-extra '{"protocol": "http"}'


docker network inspect  architecture-bionicpro_app-network | jq '.[].Containers'



docker exec airflow-webserver bash -c "
if ping -c 2 postgres-main &> /dev/null; then
    echo '✅ postgres-main доступен по сети'
else
    echo '❌ postgres-main НЕ доступен'
fi
"

docker exec airflow-webserver bash -c "
if ping -c 2 postgres_main &> /dev/null; then
    echo '✅ postgres_main доступен по сети'
else
    echo '❌ postgres_main НЕ доступен'
fi
"

python -c "
import psycopg2
try:
    conn = psycopg2.connect(
        host='postgres-main',
        port=5432,
        database='postgres',
        user='postgres',
        password='postgres123'
    )
    print('✅ Успешное подключение к основной БД')
    conn.close()
except Exception as e:
    print(f'❌ Ошибка: {e}')
"


docker exec airflow-webserver bash -c "
echo '1. Ping postgres-main:'
ping -c 2 postgres-main 2>/dev/null && echo '✅ OK' || echo '❌ FAIL'
echo ''
echo '2. DNS lookup:'
nslookup postgres-main 2>/dev/null || echo 'DNS не работает'
echo ''
echo '3. Проверка из Python:'
python3 -c \"
import psycopg2
try:
    conn = psycopg2.connect(
        host='postgres-main',
        port=5432,
        database='postgres',
        user='postgres',
        password='postgres123'
    )
    print('✅ Python подключение: OK')
    conn.close()
except Exception as e:
    print(f'❌ Python ошибка: {e}')
\"
"


docker exec airflow-webserver bash -c "
echo '1. Ping clickhouse:'
ping -c 2 clickhouse 2>/dev/null && echo '✅ OK' || echo '❌ FAIL'
echo ''
echo '2. DNS lookup:'
nslookup clickhouse 2>/dev/null || echo 'DNS не работает'
echo ''
echo '3. Проверка из Python:'
python3 -c \"
import psycopg2
try:
    conn = psycopg2.connect(
        host='postgres-main',
        port=5432,
        database='postgres',
        user='postgres',
        password='postgres123'
    )
    print('✅ Python подключение: OK')
    conn.close()
except Exception as e:
    print(f'❌ Python ошибка: {e}')
\"
"


docker exec clickhouse clickhouse-client --user admin --password admin --query "SELECT '✅ ClickHouse работает' as status" 2>/dev/null || echo "❌ Не удалось подключиться через клиент"

docker exec airflow-webserver curl -s http://clickhouse:8123/ping 2>/dev/null | grep -q "Ok" && echo "✅ Airflow видит ClickHouse" || echo "❌ Airflow не видит ClickHouse"




Перестройка
# Остановите
docker-compose down

# Пересоберите
docker-compose build --no-cache airflow-webserver airflow-scheduler airflow-triggerer

# Запустите
docker-compose up -d

# Проверьте после запуска
docker exec airflow-webserver python -c "import clickhouse_driver; print('✅ clickhouse_driver доступен')"

docker exec airflow-webserver python -c "import clickhouse_connect; print('✅ clickhouse_connect доступен')"

docker exec airflow-webserver pip install clickhouse_connect
