-- name: CreateMeterReading :one
INSERT INTO meter_readings (
    tenant_id, room_id, reading_month, reading_year,
    electric_old, electric_new, electric_price_per_kwh,
    water_old, water_new, water_price_per_m3
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: GetMeterReadingByRoomAndMonth :one
SELECT * FROM meter_readings
WHERE room_id = $1 AND reading_month = $2 AND reading_year = $3 AND tenant_id = $4
LIMIT 1;
