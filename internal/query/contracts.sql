-- name: CreateContract :one
INSERT INTO contracts (
    tenant_id, room_id, renter_name, renter_phone, renter_id_card, renter_zalo, deposit_amount, start_date, end_date, status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: GetContractByID :one
SELECT * FROM contracts
WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: ListContractsByRoom :many
SELECT * FROM contracts
WHERE room_id = $1 AND tenant_id = $2
ORDER BY start_date DESC;
