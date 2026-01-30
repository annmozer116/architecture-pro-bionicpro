-- Создание отдельных схем для CRM и телеметрии
CREATE SCHEMA IF NOT EXISTS crm;
CREATE SCHEMA IF NOT EXISTS telemetry;

-- Создание пользователя для приложения
CREATE USER app_user WITH PASSWORD 'app_password';
GRANT CONNECT ON DATABASE postgres TO app_user;

-- Предоставление прав на схемы
GRANT USAGE ON SCHEMA crm TO app_user;
GRANT USAGE ON SCHEMA telemetry TO app_user;
GRANT CREATE ON SCHEMA crm TO app_user;
GRANT CREATE ON SCHEMA telemetry TO app_user;