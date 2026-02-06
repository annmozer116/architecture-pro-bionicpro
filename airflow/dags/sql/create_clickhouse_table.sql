-- Создание витрины в ClickHouse
CREATE TABLE IF NOT EXISTS customer_telemetry_mart
(
    -- Дата агрегации
    event_date Date,
    -- Данные клиента из CRM
    customer_id UInt32,
    customer_name String,
    customer_email String,
    -- Данные протеза
    prosthesis_id UInt32,
    prosthesis_model String,
    installation_date Date,
    last_calibration_date Date,
    -- Агрегированная телеметрия
    total_events UInt32,
    avg_response_time_ms Float32,
    avg_signal_quality Float32,
    avg_battery_level Float32,
    success_rate UInt32, -- количество успешных действий
    grab_count UInt32,
    release_count UInt32,
    point_count UInt32,
    slow_responses_count UInt32, -- отклик >100ms
    failed_actions_count UInt32,  -- action_completed = false
    low_battery_events UInt32, -- battery_level < 20%

    -- Технические поля ETL
    etl_processed_at DateTime DEFAULT now(),
    etl_batch_id String,
    -- Индексы для ускорения запросов
    INDEX idx_customer_id customer_id TYPE minmax GRANULARITY 1,
    INDEX idx_prosthesis_id prosthesis_id TYPE minmax GRANULARITY 1,
    INDEX idx_event_date event_date TYPE minmax GRANULARITY 1
)
ENGINE = MergeTree()
ORDER BY (event_date, customer_id, prosthesis_id)
PARTITION BY toYYYYMM(event_date)
TTL event_date + INTERVAL 3 MONTH DELETE;  -- Автоочистка старых данных