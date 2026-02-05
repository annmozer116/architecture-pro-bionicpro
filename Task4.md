# Задание 4. Повышение оперативности и стабильности работы CRM

База данных CRM увеличилась, и выполнение запросов на массовую выгрузку данных стало приводить к значительной нагрузке на систему. Это негативно сказывается на работе OLTP-запросов: они замедляются и часто завершаются ошибками. Это, в свою очередь, влияет на оперативность и стабильность работы CRM.

Ваша задача — обеспечить разделение потоков операций: запросы на выгрузку не должны влиять на транзакционные операции в CRM.

## Реализация CDC

Для реализации CDC было добавлено следующее.

### postgres-main

Включено логическое декодирование (для чтения WAL Debezium):

```
wal_level=logical
max_replication_slots=4
max_wal_senders=4
```

### Kafka stack

- **Kafka** (KRaft, без Zookeeper), **Kafka Connect** (Debezium)
- **Debezium PostgreSQL connector**
  - `kafka-connect-init` регистрирует коннектор при старте
  - коннектор `postgres-main-cdc` настроен на чтение:
    - CRM: `crm.customers`, `crm.prostheses`
    - Телеметрия: `telemetry.telemetry_raw_events`

### Топики Kafka

- `postgres_main.crm.customers` — Customer create/update/delete
- `postgres_main.crm.prostheses` — Prosthesis create/update/delete
- `postgres_main.telemetry.telemetry_raw_events` — Telemetry events

### Таблицы в ClickHouse

- Для чтения из Kafka с начала топика используется конфиг `./clickhouse/config.d` (опция `auto_offset_reset=earliest` при необходимости задаётся там; при проблемах со стартом контейнера монтирование можно отключить и использовать скрипт сброса offset).
- **Kafka engine** — чтение из топиков:
  - `analytics.kafka_crm_customers`
  - `analytics.kafka_crm_prostheses`
  - `analytics.kafka_telemetry_events`
- **MergeTree** — хранение данных из Kafka:
  - `analytics.crm_customers_staging`
  - `analytics.crm_prostheses_staging`
  - `analytics.telemetry_events_staging`
- **Materialized views** — парсинг JSON (Debezium envelope) и запись в таблицы выше:
  - `analytics.mv_kafka_customers`
  - `analytics.mv_kafka_prostheses`
  - `analytics.mv_kafka_telemetry`
- **Витрина** — агрегация на основе staging-таблиц:
  - `analytics.customer_telemetry_mart_kafka`

### Переключение report-service на витрину из Kafka

При деплое задать переменную окружения:

- `CLICKHOUSE_TABLE=customer_telemetry_mart_kafka`

## Старт стека

```bash
docker compose up -d kafka kafka-connect kafka-connect-init
curl -s http://localhost:8087/connectors/postgres-main-cdc/status | jq
```

## Тестирование и результат

Проверка на пользователе Alex.

### Запрос до добавления новой телеметрии

```sql
SELECT event_date, customer_id, customer_name, prosthesis_model, prosthesis_id, total_events, success_rate, failed_actions_count
FROM analytics.customer_telemetry_mart_kafka
WHERE customer_id = 3
ORDER BY event_date ASC;
```

**Ответ:**

![До добавления](Task4-screenshots/1-before-adding.png)

### Добавление тестовых данных

Добавлены значения телеметрии:

- за **5 февраля** (сегодня) и за **2 февраля** (3 дня назад);
- запросы приведены в конце статьи.

Параметры вставок:

- `prothesis_id_int = 4`
- `event_timestamp`: `now()` / `CURRENT_TIMESTAMP - (INTERVAL '3 days')`
- `predicted_action`: `grab` / `grab`
- `actual_action`: `grab` / `release` (для 2 февраля — ошибочное предсказание, влияет на `success_rate`)
- `action_completed`: `true` / `false` (для 2 февраля — ошибка выполнения, влияет на `failed_actions_count`)

![Добавление 5 февраля](Task4-screenshots/2-add.png)  
![Добавление 2 февраля](Task4-screenshots/3-add.png)

### Результат в витрине

- **За 5 февраля:** увеличилось количество событий; одно успешное и одно с корректным предсказанием.
- **За 2 февраля:** увеличилось количество событий; добавлено одно неуспешное.

![Результат в витрине](Task4-screenshots/4-after-adding.png)

## Запросы на добавление данных

**Событие за 5 февраля (успешное):**

```sql
INSERT INTO telemetry.telemetry_raw_events (
  event_id,
  prothesis_id_int,
  event_timestamp,
  signal_quality,
  battery_level,
  sensor_1_value,
  sensor_2_value,
  sensor_3_value,
  predicted_action,
  prediction_confidence,
  actual_action,
  action_completed,
  response_time_ms
) VALUES (
  gen_random_uuid(),
  4,
  now(),
  85.5,
  50,
  0.1234,
  0.2345,
  0.3456,
  'grab',
  0.95,
  'grab',
  true,
  42
);
```

**Событие за 2 февраля (неуспешное, ошибочное предсказание):**

```sql
INSERT INTO telemetry.telemetry_raw_events (
  event_id,
  prothesis_id_int,
  event_timestamp,
  signal_quality,
  battery_level,
  sensor_1_value,
  sensor_2_value,
  sensor_3_value,
  predicted_action,
  prediction_confidence,
  actual_action,
  action_completed,
  response_time_ms
) VALUES (
  gen_random_uuid(),
  4,
  CURRENT_TIMESTAMP - (INTERVAL '3 days'),
  85.5,
  50,
  0.1234,
  0.2345,
  0.3456,
  'grab',
  0.95,
  'release',
  false,
  24
);
```
