-- +goose Up
CREATE TABLE reservations (
    id              uuid PRIMARY KEY,
    shop_id         text NOT NULL,
    item            text NOT NULL,
    quantity        integer NOT NULL CHECK (quantity > 0),
    status          text NOT NULL CHECK (status IN ('pending', 'confirmed', 'cancelled')),
    idempotency_key text NOT NULL,
    created_at      timestamptz NOT NULL,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (shop_id, idempotency_key)
);

-- +goose Down
DROP TABLE reservations;
