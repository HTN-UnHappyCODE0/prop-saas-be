-- name: CreateMeterReading :one
INSERT INTO meter_readings (
    tenant_id, room_id, reading_month, reading_year,
    electric_old, electric_new, electric_price_per_kwh,
    water_old, water_new, water_price_per_m3
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: GetMeterReadingByID :one
SELECT * FROM meter_readings
WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: GetMeterReadingByRoomAndMonth :one
SELECT * FROM meter_readings
WHERE room_id = $1 AND reading_month = $2 AND reading_year = $3 AND tenant_id = $4
LIMIT 1;

-- name: GetLatestMeterReadingByRoom :one
SELECT * FROM meter_readings
WHERE room_id = $1 AND tenant_id = $2
ORDER BY reading_year DESC, reading_month DESC
LIMIT 1;

-- name: ListMeterReadingsByTenant :many
SELECT * FROM meter_readings
WHERE tenant_id = $1
ORDER BY reading_year DESC, reading_month DESC;

-- name: ListMeterReadingsByRoom :many
SELECT * FROM meter_readings
WHERE room_id = $1 AND tenant_id = $2
ORDER BY reading_year DESC, reading_month DESC;

-- name: DeleteMeterReading :exec
DELETE FROM meter_readings
WHERE id = $1 AND tenant_id = $2;
