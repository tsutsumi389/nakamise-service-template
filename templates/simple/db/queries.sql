-- どの問い合わせも shop_id で絞る。

-- name: InsertActivity :exec
INSERT INTO activities (event_id, shop_id, message, occurred_at) VALUES ($1, $2, $3, $4);

-- name: ListActivities :many
SELECT * FROM activities WHERE shop_id = $1 ORDER BY occurred_at DESC, event_id DESC LIMIT $2;
