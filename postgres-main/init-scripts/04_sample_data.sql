-- Тестовые данные для CRM (схема: customers — name, email; prostheses — model, installation_date, last_calibration_date, status)
SET search_path TO crm;

INSERT INTO customers (name, email) VALUES
('John Doe',    'john@example.com'),
('Jane Smith',  'jane@example.com'),
('Alex Johnson','alex@example.com')
ON CONFLICT (email) DO NOTHING;

INSERT INTO prostheses (customer_id, model, installation_date, last_calibration_date, status) VALUES
(1, 'ProFlex 2000', '2024-01-20', '2024-06-20', 'active'),
(1, 'ProFlex 2000', '2024-02-15', '2024-07-15', 'active'),
(2, 'KneeMaster Pro', '2024-02-25', '2024-08-25', 'active'),
(3, 'HandGrip 300', '2024-03-12', '2024-09-12', 'active');

-- Тестовые данные для телеметрии (telemetry_raw_events)
-- prothesis_id связываем с протезами через UUID: a0e00000-0000-0000-0000-00000000000X для prosthesis id X
SET search_path TO telemetry;

DO $$
DECLARE
    i INTEGER;
    event_ts TIMESTAMP;
    prost_id INTEGER;
    act VARCHAR(50);
    pred VARCHAR(50);
    proth_uuid UUID;
BEGIN
    FOR prost_id IN 1..4 LOOP
        FOR i IN 1..50 LOOP
            event_ts := CURRENT_TIMESTAMP - (INTERVAL '1 hour' * (i * 2));
            act := (ARRAY['grab', 'release', 'point'])[1 + (i % 3)];
            pred := (ARRAY['grab', 'release', 'point'])[1 + ((i + 1) % 3)];

            INSERT INTO telemetry_raw_events (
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
                prost_id,
                event_ts,
                (70 + RANDOM() * 30)::DECIMAL(5,2),
                (50 + (i % 50))::INTEGER,
                (0.1 + RANDOM() * 0.9)::DECIMAL(10,4),
                (0.2 + RANDOM() * 0.8)::DECIMAL(10,4),
                (0.1 + RANDOM() * 0.9)::DECIMAL(10,4),
                pred,
                (0.7 + RANDOM() * 0.3)::DECIMAL(5,2),
                act,
                (RANDOM() > 0.1),
                (20 + (i % 80))::INTEGER
            );
        END LOOP;
    END LOOP;
END $$;
