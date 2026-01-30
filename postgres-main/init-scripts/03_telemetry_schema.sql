-- Переключение на схему телеметрии
SET search_path TO telemetry;

-- Таблица событий телеметрии
CREATE TABLE IF NOT EXISTS telemetry_events (
    event_id BIGSERIAL PRIMARY KEY,
    prosthesis_id INTEGER NOT NULL,
    sensor_type VARCHAR(50) NOT NULL,
    value DECIMAL(10,4) NOT NULL,
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    received_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    metadata JSONB
);

-- Таблица для агрегированных данных (опционально)
CREATE TABLE IF NOT EXISTS telemetry_daily_aggregates (
    date DATE NOT NULL,
    prosthesis_id INTEGER NOT NULL,
    sensor_type VARCHAR(50) NOT NULL,
    avg_value DECIMAL(10,4),
    min_value DECIMAL(10,4),
    max_value DECIMAL(10,4),
    event_count INTEGER,
    PRIMARY KEY (date, prosthesis_id, sensor_type)
);

-- Индексы для производительности
CREATE INDEX idx_telemetry_prosthesis_id ON telemetry_events(prosthesis_id);
CREATE INDEX idx_telemetry_timestamp ON telemetry_events(timestamp);
CREATE INDEX idx_telemetry_sensor_type ON telemetry_events(sensor_type);
CREATE INDEX idx_telemetry_timestamp_prosthesis ON telemetry_events(timestamp, prosthesis_id);

-- Права для пользователя
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA telemetry TO app_user;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA telemetry TO app_user;