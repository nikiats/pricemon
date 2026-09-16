-- +goose Up
CREATE TABLE revoked_tokens (
    id         uuid PRIMARY KEY,
    expires_at timestamptz NOT NULL
);

CREATE INDEX ON revoked_tokens (expires_at);

-- +goose Down
DROP TABLE revoked_tokens;
