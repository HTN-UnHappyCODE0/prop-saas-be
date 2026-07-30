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
