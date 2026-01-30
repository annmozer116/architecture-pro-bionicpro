-- Извлечение и агрегация телеметрии за последние 24 часа
WITH daily_telemetry AS (
    SELECT 
        prosthesis_id,
        sensor_type,
        COUNT(*) as event_count,
        AVG(value) as avg_value,
        MIN(value) as min_value,
        MAX(value) as max_value,
        MIN(timestamp) as first_event_time,
        MAX(timestamp) as last_event_time,
        DATE_TRUNC('day', timestamp) as event_date
    FROM telemetry.telemetry_events
    WHERE timestamp >= CURRENT_TIMESTAMP - INTERVAL '100000 hours'
    GROUP BY prosthesis_id, sensor_type, DATE_TRUNC('day', timestamp)
)
SELECT 
    prosthesis_id,
    event_date,
    -- Температура
    MAX(CASE WHEN sensor_type = 'temperature' THEN avg_value END) as temperature_avg,
    MAX(CASE WHEN sensor_type = 'temperature' THEN min_value END) as temperature_min,
    MAX(CASE WHEN sensor_type = 'temperature' THEN max_value END) as temperature_max,
    MAX(CASE WHEN sensor_type = 'temperature' THEN event_count END) as temperature_count,
    -- Давление
    MAX(CASE WHEN sensor_type = 'pressure' THEN avg_value END) as pressure_avg,
    MAX(CASE WHEN sensor_type = 'pressure' THEN min_value END) as pressure_min,
    MAX(CASE WHEN sensor_type = 'pressure' THEN max_value END) as pressure_max,
    MAX(CASE WHEN sensor_type = 'pressure' THEN event_count END) as pressure_count,
    -- Батарея
    MAX(CASE WHEN sensor_type = 'battery' THEN avg_value END) as battery_avg,
    MAX(CASE WHEN sensor_type = 'battery' THEN min_value END) as battery_min,
    MAX(CASE WHEN sensor_type = 'battery' THEN max_value END) as battery_max,
    MAX(CASE WHEN sensor_type = 'battery' THEN event_count END) as battery_count,
    -- Общие метрики
    SUM(event_count) as total_events,
    MIN(first_event_time) as first_event_time,
    MAX(last_event_time) as last_event_time
FROM daily_telemetry
GROUP BY prosthesis_id, event_date;