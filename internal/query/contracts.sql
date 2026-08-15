-- name: CreateContract :one
INSERT INTO contracts (
    tenant_id, room_id, renter_name, renter_phone, renter_id_card, renter_zalo, deposit_amount, start_date, end_date, status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: GetContractByID :one
SELECT * FROM contracts
WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: GetActiveContractByRoom :one
SELECT * FROM contracts
WHERE room_id = $1 AND tenant_id = $2 AND status = 'active'
LIMIT 1;

-- name: ListContractsByRoom :many
SELECT * FROM contracts
WHERE room_id = $1 AND tenant_id = $2
ORDER BY start_date DESC;

-- name: ListContractsByTenant :many
SELECT * FROM contracts
WHERE tenant_id = $1
ORDER BY start_date DESC;

-- name: UpdateContract :one
UPDATE contracts SET
    renter_name = $2,
    renter_phone = $3,
    renter_id_card = $4,
    renter_zalo = $5,
    deposit_amount = $6,
    start_date = $7,
    end_date = $8,
    status = $9
WHERE id = $1 AND tenant_id = $10
RETURNING *;

-- name: TerminateContract :one
UPDATE contracts SET
    status = $3
WHERE id = $1 AND tenant_id = $2
RETURNING *;

-- name: DeleteContract :exec
DELETE FROM contracts
WHERE id = $1 AND tenant_id = $2;
