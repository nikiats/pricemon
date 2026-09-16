-- +goose Up
CREATE TABLE settings (
    id                       boolean PRIMARY KEY DEFAULT true CHECK (id),
    minimum_profit           bigint NOT NULL CHECK (minimum_profit >= 0),
    maximum_buy_price        bigint NOT NULL CHECK (maximum_buy_price > 0),
    maximum_deal_age_secs    integer NOT NULL CHECK (maximum_deal_age_secs > 0),
    maximum_concurrent_deals integer NOT NULL CHECK (maximum_concurrent_deals > 0),
    updated_at               timestamptz NOT NULL DEFAULT now()
);

INSERT INTO settings (minimum_profit, maximum_buy_price, maximum_deal_age_secs, maximum_concurrent_deals)
VALUES (0, 1000000, 300, 1);

-- +goose Down
DROP TABLE settings;
