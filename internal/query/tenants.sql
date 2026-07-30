-- name: CreateTenant :one
INSERT INTO tenants (company_name, subscription_plan)
VALUES ($1, $2)
RETURNING *;

-- name: GetTenantByID :one
SELECT * FROM tenants
WHERE id = $1 LIMIT 1;

-- name: UpdateTenantSubscription :one
UPDATE tenants
SET subscription_plan = $2
WHERE id = $1
RETURNING *;
