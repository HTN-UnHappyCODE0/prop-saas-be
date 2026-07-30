-- +goose Up
CREATE TABLE invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    contract_id UUID NOT NULL REFERENCES contracts(id) ON DELETE RESTRICT,
    meter_reading_id UUID REFERENCES meter_readings(id) ON DELETE SET NULL,

    invoice_month INT NOT NULL CHECK (invoice_month BETWEEN 1 AND 12),
    invoice_year INT NOT NULL CHECK (invoice_year >= 2024),

    room_charge DECIMAL(12, 2) NOT NULL CHECK (room_charge >= 0),
    electric_charge DECIMAL(12, 2) NOT NULL CHECK (electric_charge >= 0),
    water_charge DECIMAL(12, 2) NOT NULL CHECK (water_charge >= 0),
    
    other_services JSONB DEFAULT '[]'::jsonb,
    other_charges DECIMAL(12, 2) DEFAULT 0 CHECK (other_charges >= 0),

    total_amount DECIMAL(12, 2) GENERATED ALWAYS AS (
        room_charge + electric_charge + water_charge + other_charges
    ) STORED,

    payment_status VARCHAR(20) DEFAULT 'unpaid' CHECK (payment_status IN ('unpaid', 'partial', 'paid')),
    due_date DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE IF EXISTS invoices;
