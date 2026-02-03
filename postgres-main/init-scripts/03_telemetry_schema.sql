-- Переключение на схему телеметрии
SET search_path TO telemetry;

-- Таблица событий телеметрии
CREATE TABLE telemetry_raw_events (
    event_id UUID PRIMARY KEY,
    -- prothesis_id UUID,              -- какой протез
    prothesis_id_int INTEGER,              -- какой протез (число номер)
    event_timestamp TIMESTAMP,      -- когда
    signal_quality DECIMAL(5,2),    -- качество сигнала (1-100%)
    battery_level INTEGER,          -- уровень батареи (0-100%)
    
    -- данные с миодатчиков
    sensor_1_value DECIMAL(10,4),
    sensor_2_value DECIMAL(10,4),
    sensor_3_value DECIMAL(10,4),
    
    -- что распознал чип
    predicted_action VARCHAR(50),   -- 'grab', 'release', 'point'
    prediction_confidence DECIMAL(5,2), -- уверенность (0-1)
    
    -- что сделал протез
    actual_action VARCHAR(50),      -- реальное действие
    action_completed BOOLEAN,       -- успешно ли выполнено
    response_time_ms INTEGER        -- время отклика (мс)
);

-- Индексы для производительности
CREATE INDEX idx_telemetry_prothesis_id ON telemetry_raw_events(prothesis_id_int);
CREATE INDEX idx_telemetry_timestamp ON telemetry_raw_events(event_timestamp);
CREATE INDEX idx_telemetry_timestamp_prothesis ON telemetry_raw_events(event_timestamp, prothesis_id_int);

-- Права для пользователя
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA telemetry TO app_user;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA telemetry TO app_user;