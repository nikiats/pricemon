-- +goose Up
CREATE TABLE settings (
    id                        boolean PRIMARY KEY DEFAULT true CHECK (id),
    minimum_profit            bigint NOT NULL CHECK (minimum_profit >= 0),
    maximum_buy_price         bigint NOT NULL CHECK (maximum_buy_price > 0),
    maximum_deal_age_secs     integer NOT NULL CHECK (maximum_deal_age_secs > 0),
    maximum_concurrent_trades integer NOT NULL CHECK (maximum_concurrent_trades > 0),
    task_lease_secs           integer NOT NULL CHECK (task_lease_secs > 0),
    updated_at                timestamptz NOT NULL DEFAULT now()
);

INSERT INTO settings (
    minimum_profit, maximum_buy_price, maximum_deal_age_secs, maximum_concurrent_trades, task_lease_secs
) VALUES (0, 1000000, 300, 1, 60);

CREATE TABLE executors (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name         text NOT NULL UNIQUE,
    api_key_hash bytea NOT NULL UNIQUE,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TYPE trade_status AS ENUM ('buying', 'selling', 'completed', 'failed');

CREATE TABLE trades (
    id            bigserial PRIMARY KEY,
    item_name     text NOT NULL,
    buy_platform  text NOT NULL,
    sell_platform text NOT NULL,
    buy_price     bigint NOT NULL CHECK (buy_price >= 0),
    sell_price    bigint NOT NULL CHECK (sell_price >= 0),
    status        trade_status NOT NULL,
    error         text,
    actual_at     timestamptz NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    finished_at   timestamptz,
    CONSTRAINT trades_error_matches_status CHECK ((status = 'failed') = (error IS NOT NULL)),
    CONSTRAINT trades_finished_matches_status CHECK ((status IN ('completed', 'failed')) = (finished_at IS NOT NULL))
);

CREATE INDEX ON trades (id) WHERE status IN ('buying', 'selling');
CREATE INDEX ON trades (id DESC);

CREATE TYPE task_action AS ENUM ('buy', 'sell');
CREATE TYPE task_status AS ENUM ('pending', 'leased', 'completed', 'failed');

CREATE TABLE tasks (
    id            bigserial PRIMARY KEY,
    trade_id      bigint NOT NULL REFERENCES trades(id) ON DELETE CASCADE,
    action        task_action NOT NULL,
    item_name     text NOT NULL,
    platform_name text NOT NULL,
    price         bigint NOT NULL CHECK (price >= 0),
    status        task_status NOT NULL DEFAULT 'pending',
    error         text,
    executor_id   uuid REFERENCES executors(id) ON DELETE SET NULL,
    lease_token   uuid UNIQUE,
    lease_until   timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now(),
    completed_at  timestamptz,
    CONSTRAINT tasks_one_action_per_trade UNIQUE (trade_id, action),
    CONSTRAINT tasks_error_matches_status CHECK ((status = 'failed') = (error IS NOT NULL)),
    CONSTRAINT tasks_lease_present_when_leased CHECK (
        status <> 'leased' OR (executor_id IS NOT NULL AND lease_token IS NOT NULL AND lease_until IS NOT NULL)
    )
);

CREATE INDEX ON tasks (platform_name, id) WHERE status = 'pending';
CREATE INDEX ON tasks (lease_until) WHERE status = 'leased';
CREATE INDEX ON tasks (trade_id);

-- +goose Down
DROP TABLE tasks;
DROP TYPE task_status;
DROP TYPE task_action;
DROP TABLE trades;
DROP TYPE trade_status;
DROP TABLE executors;
DROP TABLE settings;
