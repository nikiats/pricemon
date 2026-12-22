-- name: DeleteUsers :exec
DELETE FROM users;

-- name: CreateUser :exec
INSERT INTO users (login, password_hash) VALUES ($1, $2);

-- name: GetUser :one
SELECT id, login, password_hash FROM users WHERE login = $1;
