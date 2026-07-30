-- +goose Up
CREATE INDEX idx_users_tenant ON users(tenant_id);
CREATE INDEX idx_buildings_tenant ON buildings(tenant_id);
CREATE INDEX idx_rooms_tenant_building ON rooms(tenant_id, building_id);
CREATE INDEX idx_contracts_tenant_room ON contracts(tenant_id, room_id);
CREATE INDEX idx_meter_readings_tenant_room ON meter_readings(tenant_id, room_id);
CREATE INDEX idx_invoices_tenant_contract ON invoices(tenant_id, contract_id);

-- +goose Down
DROP INDEX IF EXISTS idx_invoices_tenant_contract;
DROP INDEX IF EXISTS idx_meter_readings_tenant_room;
DROP INDEX IF EXISTS idx_contracts_tenant_room;
DROP INDEX IF EXISTS idx_rooms_tenant_building;
DROP INDEX IF EXISTS idx_buildings_tenant;
DROP INDEX IF EXISTS idx_users_tenant;
