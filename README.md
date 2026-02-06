# BionicPRO — архитектура и задания

Проект по курсу «Архитектура ПО»: CRM, аутентификация, отчёты, CDC (Change Data Capture) из Postgres в ClickHouse через Kafka.

## Задания

- [**Задание 1**](Task1.md) — Аутентификация (Keycloak, LDAP, frontend, auth-service).
- [**Задание 2**](Task2.md) — Отчёты и данные пользователей (report-service, витрина в ClickHouse).
- [**Задание 3**](Task3.md) — Генерация отчётов (report-service, MinIO/S3, nginx CDN).
- [**Задание 4**](Task4.md) — CDC: разделение потоков (Postgres → Debezium → Kafka → ClickHouse).

---

## Структура проекта

| Каталог / файл | Назначение |
|----------------|------------|
| `docker-compose.yaml` | Все сервисы: Keycloak, Postgres, Kafka, ClickHouse, auth, report, frontend, MinIO, nginx и др. |
| `bionicpro-auth/` | Сервис аутентификации (Go): сессии, Keycloak, профили в `postgres-main`. |
| `frontend/` | SPA (React): логин, страницы отчётов. |
| `report-service/` | API отчётов (Go): ClickHouse, MinIO, auth. |
| `postgres-main/` | Основная БД: схемы `crm`, `telemetry`, `auth`; init-скрипты в `init-scripts/`. |
| `keycloak/` | Realm и конфиг Keycloak (realm-export-final.json). |
| `ldap/` | OpenLDAP (опционально): пользователи и роли для Keycloak. |
| `kafka/` | Скрипт регистрации коннектора Debezium (`register-debezium-connector.sh`). |
| `clickhouse/init/` | SQL: Kafka-таблицы, staging, materialized views, витрина `customer_telemetry_mart_kafka`. |
| `clickhouse/config.d/` | Опциональный конфиг Kafka consumer (при проблемах со стартом не монтировать). |
| `airflow/` | Отдельный стек Airflow: ETL Postgres → ClickHouse (batch), свой `docker-compose.yaml`. |
| `minio-init/` | Создание bucket и пользователя MinIO для report-service и nginx. |
| `nginx/` | Обратный прокси перед MinIO с кэшем (CDN для отчётов). |
| `debug_scripts/` | Скрипты для отладки CDC и перезапуска ClickHouse. |

Переменные окружения задаются в `.env` в корне проекта (см. примеры в заданиях).

---

## Команды запуска

Все команды выполняются из **корня проекта** (где лежит `docker-compose.yaml`), если не указано иное.

### 1. Аутентификация: Keycloak, auth-service, frontend

```bash
docker compose up -d keycloak_db keycloak auth-service frontend
```

- Keycloak: http://localhost:8080  
- Auth-service: http://localhost:8085  
- Frontend: http://localhost:3000  

При использовании LDAP добавьте сервис: `docker compose up -d openldap` и при необходимости настройте federation в Keycloak.

---

### 2. Отчёты: Postgres, ClickHouse, report-service

```bash
docker compose up -d postgres-main clickhouse clickhouse-init report-service
```

Дождитесь готовности ClickHouse и выполнения init (таблицы и витрина). Затем при необходимости запустите UI:

```bash
docker compose up -d clickhouse-ui
```

- Postgres: localhost:5432 (пользователь/пароль из `.env`: `POSTGRES_USER`, `POSTGRES_PASSWORD`)  
- ClickHouse HTTP: http://localhost:8123  
- ClickHouse UI: http://localhost:8081  
- Report-service: http://localhost:8086  

#### Airflow (отдельный стек, ETL batch)

Сеть должна существовать (запустите основной compose хотя бы раз). Затем из каталога `airflow/`:

```bash
# Из корня проекта поднять общую сеть, если ещё не поднята
docker compose up -d postgres-main

# Из каталога airflow
cd airflow
docker compose up -d
```

- Airflow Web UI: http://localhost:8090 (логин/пароль: admin / admin).

**Подключение Airflow к Postgres (postgres-main):** создайте connection в UI (Admin → Connections) или выполните:

```bash
docker exec airflow-webserver airflow connections add 'crm_telemetry' \
  --conn-type 'postgres' \
  --conn-host 'postgres-main' \
  --conn-schema 'postgres' \
  --conn-login 'postgres' \
  --conn-password 'postgres123' \
  --conn-port '5432'
```

Пароль замените на значение из `.env` (`POSTGRES_PASSWORD`), если оно другое. Хост `postgres-main` корректен, когда Airflow и основной compose работают в одной Docker-сети (`architecture-bionicpro_app-network`).

---

### 3. S3 (MinIO) и nginx CDN

```bash
docker compose up -d minio minio-init nginx-minio-cdn
```

- MinIO Console: http://localhost:9001  
- MinIO API: localhost:9002  
- CDN (раздача отчётов): http://localhost:8083  

Подробнее — в [nginx/README.md](nginx/README.md).

---

### 4. CDC: Kafka, Debezium, ClickHouse

Полный цикл: Postgres (WAL) → Debezium → Kafka → ClickHouse (Kafka engine + materialized views → витрина).

```bash
# Postgres и Kafka должны быть запущены
docker compose up -d postgres-main kafka kafka-connect kafka-connect-init clickhouse clickhouse-init
```

Опционально: AKHQ (просмотр топиков), UI ClickHouse:

```bash
docker compose up -d akhq clickhouse-ui
```

- Kafka: localhost:9092  
- Kafka Connect (Debezium): http://localhost:8087  
- AKHQ: http://localhost:8088  

Чтобы report-service отдавал данные из витрины, собранной по CDC, задайте при деплое: `CLICKHOUSE_TABLE=customer_telemetry_mart_kafka`.

Если в ClickHouse нет данных при наличии сообщений в Kafka, см. [debug_scripts/clickhouse-restart-cdc.sh](debug_scripts/clickhouse-restart-cdc.sh) и [Task4.md](Task4.md).
