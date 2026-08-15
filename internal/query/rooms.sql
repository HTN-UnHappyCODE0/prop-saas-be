-- name: CreateRoom :one
INSERT INTO rooms (tenant_id, building_id, room_number, base_price, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetRoomByID :one
SELECT * FROM rooms
WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: ListRoomsByBuilding :many
SELECT * FROM rooms
WHERE building_id = $1 AND tenant_id = $2
ORDER BY room_number ASC;

-- name: ListRoomsByTenant :many
SELECT * FROM rooms
WHERE tenant_id = $1
ORDER BY room_number ASC;

-- name: UpdateRoom :one
UPDATE rooms
SET room_number = $3, base_price = $4, status = $5
WHERE id = $1 AND tenant_id = $2
RETURNING *;

-- name: UpdateRoomStatus :one
UPDATE rooms
SET status = $3
WHERE id = $1 AND tenant_id = $2
RETURNING *;

-- name: DeleteRoom :exec
DELETE FROM rooms
WHERE id = $1 AND tenant_id = $2;
