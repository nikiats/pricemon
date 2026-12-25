-- name: ListDealsPage :many
SELECT
    summary.item_id,
    items.sku AS item_sku,
    summary.buy_platform_id,
    buy_platform.name AS buy_platform_name,
    summary.sell_platform_id,
    sell_platform.name AS sell_platform_name,
    summary.buy_price,
    summary.sell_price,
    buy_offer.quantity AS buy_quantity,
    sell_offer.quantity AS sell_quantity,
    summary.actual_at
FROM summary
JOIN items ON items.id = summary.item_id
JOIN platforms AS buy_platform ON buy_platform.id = summary.buy_platform_id
JOIN platforms AS sell_platform ON sell_platform.id = summary.sell_platform_id
LEFT JOIN offers AS buy_offer ON buy_offer.item_id = summary.item_id AND buy_offer.platform_id = summary.buy_platform_id AND buy_offer.side = 'sell'
LEFT JOIN offers AS sell_offer ON sell_offer.item_id = summary.item_id AND sell_offer.platform_id = summary.sell_platform_id AND sell_offer.side = 'buy'
WHERE (sqlc.narg(max_age_seconds)::integer IS NULL
    OR summary.actual_at >= now() - sqlc.narg(max_age_seconds)::integer * interval '1 second')
ORDER BY summary.profit DESC, summary.item_id
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);
