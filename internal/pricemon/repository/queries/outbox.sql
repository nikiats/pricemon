-- name: InsertOutboxMessage :exec
INSERT INTO outbox (key, payload)
VALUES ($1, $2);

-- name: FetchOutboxMessages :many
SELECT id, key, payload FROM outbox
ORDER BY id
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: DeleteOutboxMessages :exec
DELETE FROM outbox
WHERE id = ANY(sqlc.arg(ids)::bigint[]);
