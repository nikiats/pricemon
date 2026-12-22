-- name: ListDealsPage :many
SELECT
    summary.item_id,
    items.name AS item_name,
    items.sku AS item_sku,
    summary.buy_platform_id,
    buy_platform.name AS buy_platform_name,
    summary.sell_platform_id,
    sell_platform.name AS sell_platform_name,
    summary.buy_price,
    summary.sell_price,
    summary.actual_at
FROM summary
JOIN items ON items.id = summary.item_id
JOIN platforms AS buy_platform ON buy_platform.id = summary.buy_platform_id
JOIN platforms AS sell_platform ON sell_platform.id = summary.sell_platform_id
ORDER BY summary.profit DESC, summary.item_id
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);
