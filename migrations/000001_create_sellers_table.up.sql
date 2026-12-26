-- Create sellers table
CREATE TABLE sellers (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    contact_info VARCHAR(255) NOT NULL,
    registration_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX idx_sellers_registration_date
    ON sellers(registration_date);

-- Add comments
COMMENT ON TABLE sellers IS 'Таблица продавцов CRM системы';
COMMENT ON COLUMN sellers.name IS 'Имя продавца';
COMMENT ON COLUMN sellers.contact_info IS 'Контактная информация продавца';
