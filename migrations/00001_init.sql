-- +goose Up
CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    login text NOT NULL UNIQUE,
    password_hash text NOT NULL
);

CREATE TABLE platforms (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE items (
    id   bigserial PRIMARY KEY,
    sku  text NOT NULL UNIQUE
);

CREATE TABLE collectors (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    platform_id  uuid NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
    name         text NOT NULL,
    api_key_hash bytea NOT NULL UNIQUE,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX ON collectors (platform_id);

CREATE TYPE offer_side AS ENUM ('buy', 'sell');

CREATE TABLE offers (
    id          bigserial PRIMARY KEY,
    platform_id uuid NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
    item_id     bigint NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    side        offer_side NOT NULL,
    price       bigint NOT NULL CHECK (price >= 0),
    quantity    bigint NOT NULL DEFAULT 1 CHECK (quantity > 0),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (platform_id, item_id, side)
);

CREATE INDEX ON offers (item_id, side, price);

CREATE TABLE summary (
    id               bigserial PRIMARY KEY,
    item_id          bigint NOT NULL UNIQUE REFERENCES items(id) ON DELETE CASCADE,
    buy_platform_id  uuid NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
    sell_platform_id uuid NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
    buy_price        bigint NOT NULL,
    sell_price       bigint NOT NULL,
    profit           bigint GENERATED ALWAYS AS (sell_price - buy_price) STORED,
    actual_at        timestamptz NOT NULL,
    updated_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX ON summary (profit DESC);

CREATE TABLE revoked_tokens (
    id uuid PRIMARY KEY,
    expires_at timestamptz NOT NULL
);

CREATE INDEX ON revoked_tokens (expires_at);

-- +goose Down
DROP TABLE revoked_tokens;
DROP TABLE summary;
DROP TABLE offers;
DROP TYPE offer_side;
DROP TABLE collectors;
DROP TABLE items;
DROP TABLE platforms;
DROP TABLE users;
