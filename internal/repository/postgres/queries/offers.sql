-- name: UpsertItem :one
INSERT INTO items (sku)
VALUES ($1)
ON CONFLICT (sku) DO UPDATE SET sku = EXCLUDED.sku
RETURNING id;

-- name: GetItemBySKU :one
SELECT id FROM items WHERE sku = $1;

-- name: GetOffer :one
SELECT offers.price, offers.quantity FROM offers
JOIN items ON items.id = offers.item_id
WHERE offers.platform_id = $1 AND items.sku = $2 AND offers.side = $3;

-- name: UpsertOffer :one
INSERT INTO offers (platform_id, item_id, side, price, quantity)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (platform_id, item_id, side)
DO UPDATE SET price = EXCLUDED.price, quantity = EXCLUDED.quantity, updated_at = now()
RETURNING (xmax = 0)::boolean AS created;

-- name: DeleteOffer :execrows
DELETE FROM offers
WHERE platform_id = $1
  AND item_id = $2
  AND side = $3;

-- name: LockItem :one
SELECT sku FROM items
WHERE id = $1
FOR UPDATE;

-- name: ListOffersOfItem :many
SELECT
    offers.platform_id,
    platforms.name AS platform_name,
    offers.side,
    offers.price,
    offers.updated_at
FROM offers
JOIN platforms ON platforms.id = offers.platform_id
WHERE offers.item_id = $1
ORDER BY offers.platform_id, offers.side;

-- name: UpsertBestDeal :execrows
INSERT INTO summary (item_id, buy_platform_id, sell_platform_id, buy_price, sell_price, actual_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (item_id) DO UPDATE
SET buy_platform_id  = EXCLUDED.buy_platform_id,
    sell_platform_id = EXCLUDED.sell_platform_id,
    buy_price        = EXCLUDED.buy_price,
    sell_price       = EXCLUDED.sell_price,
    actual_at        = EXCLUDED.actual_at,
    updated_at       = now()
WHERE (summary.buy_platform_id, summary.sell_platform_id, summary.buy_price, summary.sell_price, summary.actual_at)
    IS DISTINCT FROM (EXCLUDED.buy_platform_id, EXCLUDED.sell_platform_id, EXCLUDED.buy_price, EXCLUDED.sell_price, EXCLUDED.actual_at);

-- name: DeleteBestDeal :exec
DELETE FROM summary
WHERE item_id = $1;
