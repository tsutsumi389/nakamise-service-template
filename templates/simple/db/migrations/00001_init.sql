-- +goose Up
CREATE TABLE activities (
    event_id    uuid PRIMARY KEY,
    shop_id     text NOT NULL,
    message     text NOT NULL,
    occurred_at timestamptz NOT NULL
);
CREATE INDEX activities_shop ON activities (shop_id, occurred_at DESC, event_id DESC);

-- +goose Down
DROP TABLE activities;
