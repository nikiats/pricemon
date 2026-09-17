-- name: CountActiveTrades :one
SELECT count(*) FROM trades
WHERE status IN ('buying', 'selling');

-- name: CreateTrade :one
INSERT INTO trades (item_name, buy_platform, sell_platform, buy_price, sell_price, status, actual_at)
VALUES ($1, $2, $3, $4, $5, 'buying', $6)
RETURNING *;

-- name: GetTrade :one
SELECT * FROM trades
WHERE id = $1;

-- name: ListTradesPage :many
SELECT * FROM trades
ORDER BY id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: StartSellingTrade :exec
UPDATE trades
SET status = 'selling'
WHERE id = $1;

-- name: CompleteTrade :exec
UPDATE trades
SET status = 'completed', finished_at = now()
WHERE id = $1;

-- name: FailTrade :exec
UPDATE trades
SET status = 'failed', error = $2, finished_at = now()
WHERE id = $1;

-- name: FailTrades :execrows
UPDATE trades
SET status = 'failed', error = sqlc.arg(reason), finished_at = now()
WHERE id = ANY(sqlc.arg(ids)::bigint[])
  AND status IN ('buying', 'selling');

-- name: FailActiveTrades :execrows
UPDATE trades
SET status = 'failed', error = sqlc.arg(reason), finished_at = now()
WHERE status IN ('buying', 'selling');
