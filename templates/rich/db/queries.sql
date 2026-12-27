-- どの問い合わせも shop_id で絞る。

-- name: InsertReservation :execrows
INSERT INTO reservations (id, shop_id, item, quantity, status, idempotency_key, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (shop_id, idempotency_key) DO NOTHING;

-- name: GetReservationByKey :one
SELECT * FROM reservations WHERE shop_id = $1 AND idempotency_key = $2;

-- name: GetReservation :one
SELECT * FROM reservations WHERE shop_id = $1 AND id = $2;

-- name: LockReservation :one
SELECT * FROM reservations WHERE shop_id = $1 AND id = $2 FOR UPDATE;

-- name: UpdateReservationStatus :exec
UPDATE reservations SET status = $3, updated_at = now() WHERE shop_id = $1 AND id = $2;
