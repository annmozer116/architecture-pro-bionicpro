-- Извлечение данных из CRM (схема crm: customers, prostheses)
SELECT 
    c.id as customer_id,
    c.name as customer_name,
    c.email as customer_email,
    p.id as prosthesis_id,
    p.model as prosthesis_model,
    p.installation_date,
    p.last_calibration_date,
    p.status as prosthesis_status,
    DATE_TRUNC('day', CURRENT_TIMESTAMP)::date as extraction_date
FROM crm.customers c
LEFT JOIN crm.prostheses p ON c.id = p.customer_id
WHERE p.id IS NOT NULL
  AND p.status = 'active';
