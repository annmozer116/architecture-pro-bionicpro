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


# Перестройка
## Остановите
docker-compose down

## Пересоберите
docker-compose build --no-cache airflow-webserver airflow-scheduler airflow-triggerer

## Запустите
docker-compose up -d

## Проверьте после запуска
docker exec airflow-webserver python -c "import clickhouse_driver; print('✅ clickhouse_driver доступен')"

docker exec airflow-webserver python -c "import clickhouse_connect; print('✅ clickhouse_connect доступен')"

docker exec airflow-webserver pip install clickhouse_connect
