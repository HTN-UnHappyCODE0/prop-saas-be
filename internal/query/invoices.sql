-- name: CreateInvoice :one
INSERT INTO invoices (
    tenant_id, contract_id, meter_reading_id, invoice_month, invoice_year,
    room_charge, electric_charge, water_charge, other_services, other_charges,
    payment_status, due_date
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
) RETURNING *;

-- name: GetInvoiceByID :one
SELECT * FROM invoices
WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: UpdateInvoicePaymentStatus :one
UPDATE invoices
SET payment_status = $3
WHERE id = $1 AND tenant_id = $2
RETURNING *;
