-- name: GetSettings :one
SELECT * FROM settings;

-- name: UpdateSettings :one
UPDATE settings
SET minimum_profit           = $1,
    maximum_buy_price        = $2,
    maximum_deal_age_secs    = $3,
    maximum_concurrent_deals = $4,
    updated_at               = now()
RETURNING *;
