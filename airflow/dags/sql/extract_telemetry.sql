-- Агрегация телеметрии из telemetry_raw_events за последние 48 часов
SELECT 
    DATE(event_timestamp) as event_date,
    prothesis_id_int as prosthesis_id,
    COUNT(*)::int as total_events,
    COALESCE(AVG(response_time_ms), 0)::float as avg_response_time_ms,
    COALESCE(AVG(signal_quality), 0)::float as avg_signal_quality,
    COALESCE(AVG(battery_level), 0)::float as avg_battery_level,
    COUNT(*) FILTER (WHERE action_completed = true)::int as success_rate,
    COUNT(*) FILTER (WHERE actual_action = 'grab')::int as grab_count,
    COUNT(*) FILTER (WHERE actual_action = 'release')::int as release_count,
    COUNT(*) FILTER (WHERE actual_action = 'point')::int as point_count,
    COUNT(*) FILTER (WHERE response_time_ms > 100)::int as slow_responses_count,
    COUNT(*) FILTER (WHERE action_completed = false)::int as failed_actions_count,
    COUNT(*) FILTER (WHERE battery_level < 20)::int as low_battery_events
FROM telemetry.telemetry_raw_events
WHERE event_timestamp >= CURRENT_TIMESTAMP - INTERVAL '48 hours'
GROUP BY DATE(event_timestamp), prothesis_id_int;
