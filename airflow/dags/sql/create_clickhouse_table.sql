-- Создание витрины в ClickHouse
CREATE TABLE IF NOT EXISTS customer_telemetry_mart
(
    -- Дата агрегации
    event_date Date,
    -- Данные клиента из CRM
    customer_id UInt32,
    customer_name String,
    customer_email String,
    customer_phone String,
    registration_date Date,
    -- Данные протеза
    prosthesis_id UInt32,
    prosthesis_model String,
    serial_number String,
    installation_date Date,
    warranty_until Date,
    -- Агрегированная телеметрия
    temperature_avg Float32,
    temperature_min Float32,
    temperature_max Float32,
    temperature_count UInt32,
    pressure_avg Float32,
    pressure_min Float32,
    pressure_max Float32,
    pressure_count UInt32,
    battery_avg Float32,
    battery_min Float32,
    battery_max Float32,
    battery_count UInt32,
    total_events UInt32,
    first_event_time DateTime,
    last_event_time DateTime,
    -- Вычисляемые поля
    active_hours Float32,
    is_active UInt8,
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