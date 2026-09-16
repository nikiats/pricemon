-- +goose Up
CREATE TABLE outbox (
    id         bigserial PRIMARY KEY,
    key        text NOT NULL,
    payload    jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE outbox;
