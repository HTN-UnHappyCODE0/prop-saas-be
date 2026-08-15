-- name: CreateBuilding :one
INSERT INTO buildings (tenant_id, name, address, latitude, longitude)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetBuildingByID :one
SELECT * FROM buildings
WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: ListBuildingsByTenant :many
SELECT * FROM buildings
WHERE tenant_id = $1
ORDER BY name ASC;

-- name: UpdateBuilding :one
UPDATE buildings
SET name = $3, address = $4, latitude = $5, longitude = $6
WHERE id = $1 AND tenant_id = $2
RETURNING *;

-- name: DeleteBuilding :exec
DELETE FROM buildings
WHERE id = $1 AND tenant_id = $2;
