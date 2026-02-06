-- Переключение на схему CRM
SET search_path TO crm;

-- Таблица клиентов
CREATE TABLE IF NOT EXISTS customers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL
);

-- Таблица протезов
CREATE TABLE IF NOT EXISTS prostheses (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id),
    model VARCHAR(50) NOT NULL,
    installation_date DATE NOT NULL,
    last_calibration_date DATE,
    status VARCHAR(20) DEFAULT 'active'
);

-- Индексы
CREATE INDEX idx_prostheses_customer_id ON prostheses(customer_id);
CREATE INDEX idx_customers_email ON customers(email);

-- Права для пользователя
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA crm TO app_user;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA crm TO app_user;