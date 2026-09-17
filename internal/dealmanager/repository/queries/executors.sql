-- name: ListExecutors :many
SELECT * FROM executors
ORDER BY created_at;

-- name: CreateExecutor :one
INSERT INTO executors (name, api_key_hash)
VALUES ($1, $2)
RETURNING *;

-- name: DeleteExecutor :execrows
DELETE FROM executors
WHERE id = $1;

-- name: SetExecutorAPIKey :one
UPDATE executors
SET api_key_hash = $2
WHERE id = $1
RETURNING *;

-- name: GetExecutorByAPIKeyHash :one
SELECT * FROM executors
WHERE api_key_hash = $1;
