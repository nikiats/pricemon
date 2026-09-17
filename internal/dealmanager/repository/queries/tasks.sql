-- name: CreateTask :one
INSERT INTO tasks (trade_id, action, item_name, platform_name, price)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetTask :one
SELECT * FROM tasks
WHERE id = $1;

-- name: ListTasksPage :many
SELECT * FROM tasks
ORDER BY id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: ListTradeTasks :many
SELECT * FROM tasks
WHERE trade_id = $1
ORDER BY id;

-- name: ClaimTask :one
UPDATE tasks
SET status      = 'leased',
    executor_id = sqlc.arg(executor_id),
    lease_token = gen_random_uuid(),
    lease_until = now() + make_interval(secs => sqlc.arg(lease_secs)::int)
WHERE id = (
    SELECT id FROM tasks
    WHERE status = 'pending'
      AND (sqlc.narg(platform_name)::text IS NULL OR platform_name = sqlc.narg(platform_name)::text)
    ORDER BY id
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING *;

-- name: ExtendTaskLease :one
UPDATE tasks
SET lease_until = now() + make_interval(secs => sqlc.arg(lease_secs)::int)
WHERE lease_token = sqlc.arg(lease_token)
  AND status = 'leased'
  AND lease_until > now()
RETURNING *;

-- name: LockLeasedTask :one
SELECT * FROM tasks
WHERE lease_token = $1
  AND status = 'leased'
  AND lease_until > now()
FOR UPDATE;

-- name: CompleteTask :exec
UPDATE tasks
SET status = 'completed', completed_at = now()
WHERE id = $1;

-- name: FailTask :exec
UPDATE tasks
SET status = 'failed', error = $2, completed_at = now()
WHERE id = $1;

-- name: ExpireTaskLeases :many
UPDATE tasks
SET status = 'failed', error = sqlc.arg(reason), completed_at = now()
WHERE status = 'leased'
  AND lease_until <= now()
RETURNING trade_id;

-- name: FailPendingTasks :exec
UPDATE tasks
SET status = 'failed', error = sqlc.arg(reason), completed_at = now()
WHERE status IN ('pending', 'leased');
