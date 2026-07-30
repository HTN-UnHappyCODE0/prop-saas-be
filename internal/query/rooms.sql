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

-- name: UpdateRoomStatus :one
UPDATE rooms
SET status = $3
WHERE id = $1 AND tenant_id = $2
RETURNING *;
