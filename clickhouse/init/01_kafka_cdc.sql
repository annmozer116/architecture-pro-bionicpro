-- ClickHouse: ingest from Kafka (Debezium CDC) and view with same structure as customer_telemetry_mart
-- Run after Kafka and Debezium are producing to topics.
CREATE DATABASE IF NOT EXISTS analytics;

USE analytics;
DROP VIEW IF EXISTS analytics.customer_telemetry_mart_kafka;DROP TABLE IF EXISTS analytics.mv_kafka_telemetry;
DROP TABLE IF EXISTS analytics.mv_kafka_prostheses;
DROP TABLE IF EXISTS analytics.mv_kafka_customers;
DROP TABLE IF EXISTS analytics.telemetry_events_staging;
DROP TABLE IF EXISTS analytics.crm_prostheses_staging;
DROP TABLE IF EXISTS analytics.crm_customers_staging;
DROP TABLE IF EXISTS analytics.kafka_telemetry_events;
DROP TABLE IF EXISTS analytics.kafka_crm_prostheses;
DROP TABLE IF EXISTS analytics.kafka_crm_customers;

-- ========== Kafka engine tables (raw Debezium envelope, one String column) ==========
CREATE TABLE IF NOT EXISTS analytics.kafka_crm_customers
(
    message String
)
ENGINE = Kafka
SETTINGS
    kafka_broker_list = 'kafka:29092',
    kafka_topic_list = 'postgres_main.crm.customers',
    kafka_group_name = 'clickhouse_crm_customers',
    kafka_format = 'LineAsString',
    kafka_num_consumers = 1;

CREATE TABLE IF NOT EXISTS analytics.kafka_crm_prostheses
(
    message String
)
ENGINE = Kafka
SETTINGS
    kafka_broker_list = 'kafka:29092',
    kafka_topic_list = 'postgres_main.crm.prostheses',
    kafka_group_name = 'clickhouse_crm_prostheses',
    kafka_format = 'LineAsString',
    kafka_num_consumers = 1;

CREATE TABLE IF NOT EXISTS analytics.kafka_telemetry_events
(
    message String
)
ENGINE = Kafka
SETTINGS
    kafka_broker_list = 'kafka:29092',
    kafka_topic_list = 'postgres_main.telemetry.telemetry_raw_events',
    kafka_group_name = 'clickhouse_telemetry_events',
    kafka_format = 'LineAsString',
    kafka_num_consumers = 1;

-- ========== Staging MergeTree tables (persisted from Kafka) ==========
-- CRM customers: latest state per id (ReplacingMergeTree by _ts_ms)
CREATE TABLE IF NOT EXISTS analytics.crm_customers_staging
(
    id UInt32,
    name String,
    email String,
    _op String,
    _ts_ms UInt64
)
ENGINE = ReplacingMergeTree(_ts_ms)
ORDER BY id;

-- CRM prostheses: latest state per id
CREATE TABLE IF NOT EXISTS analytics.crm_prostheses_staging
(
    id UInt32,
    customer_id UInt32,
    model String,
    installation_date Date,
    last_calibration_date Nullable(Date),
    status String,
    _op String,
    _ts_ms UInt64
)
ENGINE = ReplacingMergeTree(_ts_ms)
ORDER BY id;

-- Telemetry events: append-only
CREATE TABLE IF NOT EXISTS analytics.telemetry_events_staging
(
    event_id UUID,
    prothesis_id_int UInt32,
    event_timestamp DateTime64(3),
    signal_quality Float32,
    battery_level UInt8,
    actual_action String,
    action_completed UInt8,
    response_time_ms Int32,
    _ts_ms UInt64
)
ENGINE = MergeTree()
ORDER BY (_ts_ms, event_id);

-- ========== Materialized views: parse Debezium JSON and insert into staging ==========
-- Customers: only insert when 'after' is present (c/u), skip deletes for simplicity
CREATE MATERIALIZED VIEW IF NOT EXISTS analytics.mv_kafka_customers TO analytics.crm_customers_staging AS
SELECT
    toUInt32(JSONExtractUInt(message, 'payload', 'after', 'id')) AS id,
    JSONExtractString(message,'payload', 'after', 'name') AS name,
    JSONExtractString(message,'payload', 'after', 'email') AS email,
    JSONExtractString(message,'payload', 'op') AS _op,
    toUInt64(JSONExtractUInt(message, 'payload', 'source', 'ts_ms')) AS _ts_ms
FROM analytics.kafka_crm_customers
WHERE JSONHas(message, 'payload', 'after') AND JSONExtractString(message,'payload', 'after', 'id') != '';

-- Debezium Date = int32 days since epoch (io.debezium.time.Date). Convert: days * 86400 -> toDateTime -> toDate.
CREATE MATERIALIZED VIEW IF NOT EXISTS analytics.mv_kafka_prostheses TO analytics.crm_prostheses_staging AS
SELECT
    toUInt32(JSONExtractUInt(message, 'payload','after', 'id')) AS id,
    toUInt32(JSONExtractUInt(message, 'payload','after', 'customer_id')) AS customer_id,
    JSONExtractString(message,'payload', 'after', 'model') AS model,
    toDate(toDateTime(JSONExtractUInt(message, 'payload','after', 'installation_date') * 86400)) AS installation_date,
    if(JSONExtractUInt(message, 'payload','after', 'last_calibration_date') = 0, NULL, toDate(toDateTime(JSONExtractUInt(message, 'payload','after', 'last_calibration_date') * 86400))) AS last_calibration_date,
    JSONExtractString(message,'payload', 'after', 'status') AS status,
    JSONExtractString(message,'payload', 'op') AS _op,
    toUInt64(JSONExtractUInt(message, 'payload', 'source', 'ts_ms')) AS _ts_ms
FROM analytics.kafka_crm_prostheses
WHERE JSONHas(message, 'payload','after') AND JSONExtractString(message, 'payload','after', 'id') != '';

-- event_timestamp from Debezium: numeric (microseconds since epoch). Decimals: string after decimal.handling.mode=string.
CREATE MATERIALIZED VIEW IF NOT EXISTS analytics.mv_kafka_telemetry TO analytics.telemetry_events_staging AS
SELECT
    toUUID(JSONExtractString(message, 'payload','after', 'event_id')) AS event_id,
    toUInt32(JSONExtractUInt(message,'payload', 'after', 'prothesis_id_int')) AS prothesis_id_int,
    toDateTime64(toFloat64(JSONExtractUInt(message, 'payload','after', 'event_timestamp')) / 1000000.0, 3) AS event_timestamp,
    toFloat32(JSONExtractString(message, 'payload','after', 'signal_quality')) AS signal_quality,
    toUInt8(JSONExtractUInt(message, 'payload','after', 'battery_level')) AS battery_level,
    JSONExtractString(message,'payload', 'after', 'actual_action') AS actual_action,
    if(JSONExtractBool(message,'payload', 'after', 'action_completed'), 1, 0) AS action_completed,
    toInt32(JSONExtractInt(message, 'payload','after', 'response_time_ms')) AS response_time_ms,
    toUInt64(JSONExtractUInt(message, 'payload','source', 'ts_ms')) AS _ts_ms
FROM analytics.kafka_telemetry_events
WHERE JSONHas(message,'payload', 'after') AND JSONExtractString(message, 'payload','after', 'event_id') != '';

-- ========== View: same structure as customer_telemetry_mart (for reports) ==========
-- Aggregates Kafka-sourced telemetry by event_date + customer + prosthesis, joins CRM.
CREATE VIEW IF NOT EXISTS analytics.customer_telemetry_mart_kafka AS
SELECT
    toDate(e.event_timestamp) AS event_date,
    p.customer_id AS customer_id,
    c.name AS customer_name,
    c.email AS customer_email,
    e.prothesis_id_int AS prosthesis_id,
    p.model AS prosthesis_model,
    p.installation_date AS installation_date,
    ifNull(p.last_calibration_date, toDate(0)) AS last_calibration_date,
    count() AS total_events,
    avg(e.response_time_ms) AS avg_response_time_ms,
    avg(e.signal_quality) AS avg_signal_quality,
    avg(e.battery_level) AS avg_battery_level,
    countIf(e.action_completed = 1) AS success_rate,
    countIf(e.actual_action = 'grab') AS grab_count,
    countIf(e.actual_action = 'release') AS release_count,
    countIf(e.actual_action = 'point') AS point_count,
    countIf(e.response_time_ms > 100) AS slow_responses_count,
    countIf(e.action_completed = 0) AS failed_actions_count,
    countIf(e.battery_level < 20) AS low_battery_events,
    now() AS etl_processed_at,
    'kafka_cdc' AS etl_batch_id
FROM analytics.telemetry_events_staging AS e
INNER JOIN (
    SELECT id, argMax(customer_id, _ts_ms) AS customer_id, argMax(model, _ts_ms) AS model,
           argMax(installation_date, _ts_ms) AS installation_date, argMax(last_calibration_date, _ts_ms) AS last_calibration_date
    FROM analytics.crm_prostheses_staging
    GROUP BY id
) AS p ON p.id = e.prothesis_id_int
INNER JOIN (
    SELECT id, argMax(name, _ts_ms) AS name, argMax(email, _ts_ms) AS email
    FROM analytics.crm_customers_staging
    GROUP BY id
) AS c ON c.id = p.customer_id
GROUP BY
    event_date,
    p.customer_id,
    c.name,
    c.email,
    e.prothesis_id_int,
    p.model,
    p.installation_date,
    last_calibration_date;
