-- +goose Up
CREATE TABLE meter_readings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE RESTRICT,
    reading_month INT NOT NULL CHECK (reading_month BETWEEN 1 AND 12),
    reading_year INT NOT NULL CHECK (reading_year >= 2024),

    electric_old INT NOT NULL CHECK (electric_old >= 0),
    electric_new INT NOT NULL,
    electric_usage INT GENERATED ALWAYS AS (electric_new - electric_old) STORED,
    electric_price_per_kwh DECIMAL(10, 2) NOT NULL CHECK (electric_price_per_kwh >= 0),

    water_old INT NOT NULL CHECK (water_old >= 0),
    water_new INT NOT NULL,
    water_usage INT GENERATED ALWAYS AS (water_new - water_old) STORED,
    water_price_per_m3 DECIMAL(10, 2) NOT NULL CHECK (water_price_per_m3 >= 0),

    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT uk_room_reading_period UNIQUE (room_id, reading_month, reading_year),
    CONSTRAINT chk_electric_valid CHECK (electric_new >= electric_old),
    CONSTRAINT chk_water_valid CHECK (water_new >= water_old)
);

-- +goose Down
DROP TABLE IF EXISTS meter_readings;
