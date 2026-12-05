-- Схема и таблица car-service.

CREATE SCHEMA IF NOT EXISTS cars;

CREATE TABLE IF NOT EXISTS cars.cars (
    id                  SERIAL PRIMARY KEY,
    brand               VARCHAR(100) NOT NULL CHECK (length(trim(brand)) > 0),
    model               VARCHAR(100) NOT NULL CHECK (length(trim(model)) > 0),
    registration_number VARCHAR(20)  NOT NULL UNIQUE CHECK (length(trim(registration_number)) > 0),
    status              VARCHAR(20)  NOT NULL DEFAULT 'available'
                        CHECK (status IN ('available', 'unavailable')),
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT now()
);
