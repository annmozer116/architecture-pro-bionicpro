-- Извлечение данных из CRM системы (схема crm)
SELECT 
    c.id as customer_id,
    c.name as customer_name,
    c.email as customer_email,
    c.phone as customer_phone,
    c.registration_date,
    c.address,
    p.id as prosthesis_id,
    p.model as prosthesis_model,
    p.serial_number,
    p.installation_date,
    p.warranty_until,
    p.status as prosthesis_status,
    DATE_TRUNC('day', CURRENT_TIMESTAMP) as extraction_date
FROM crm.customers c
LEFT JOIN crm.prostheses p ON c.id = p.customer_id
WHERE p.installation_date IS NOT NULL
  AND p.status = 'active';