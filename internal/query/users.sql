-- name: CreateUser :one
INSERT INTO users (tenant_id, email, password_hash, full_name, phone, role)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1 LIMIT 1;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: ListUsersByTenant :many
SELECT id, tenant_id, email, full_name, phone, role, created_at FROM users
WHERE tenant_id = $1
ORDER BY created_at DESC;
