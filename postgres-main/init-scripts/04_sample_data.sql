-- Тестовые данные для CRM
SET search_path TO crm;

INSERT INTO customers (name, email, phone, registration_date) VALUES
('Иван Петров', 'ivan@example.com', '+79161234567', '2024-01-15'),
('Мария Сидорова', 'maria@example.com', '+79162345678', '2024-02-20'),
('Алексей Иванов', 'alex@example.com', '+79163456789', '2024-03-10');

INSERT INTO prostheses (customer_id, model, serial_number, installation_date) VALUES
(1, 'ProFlex 2000', 'PF2000-001', '2024-01-20'),
(1, 'ProFlex 2000', 'PF2000-002', '2024-02-15'),
(2, 'KneeMaster Pro', 'KM-PRO-001', '2024-02-25'),
(3, 'HandGrip 300', 'HG300-001', '2024-03-12');

-- Тестовые данные для телеметрии
SET search_path TO telemetry;

-- Генерация тестовых событий телеметрии
DO $$
DECLARE
    i INTEGER;
    event_time TIMESTAMP;
    prost_id INTEGER;
    sensor_val DECIMAL;
BEGIN
    FOR prost_id IN 1..4 LOOP
        FOR i IN 1..100 LOOP
            event_time := CURRENT_TIMESTAMP - (INTERVAL '1 day' * i);
            
            -- Температура
            INSERT INTO telemetry_events (prosthesis_id, sensor_type, value, timestamp)
            VALUES (prost_id, 'temperature', 36.5 + (RANDOM() * 2 - 1), event_time);
            
            -- Давление
            INSERT INTO telemetry_events (prosthesis_id, sensor_type, value, timestamp)
            VALUES (prost_id, 'pressure', 100 + (RANDOM() * 20 - 10), event_time + INTERVAL '1 minute');
            
            -- Уровень заряда
            INSERT INTO telemetry_events (prosthesis_id, sensor_type, value, timestamp)
            VALUES (prost_id, 'battery', 80 + (RANDOM() * 20 - 10), event_time + INTERVAL '2 minute');
        END LOOP;
    END LOOP;
END $$;