-- name: CreateUser :one
INSERT INTO users (email, password_hash, display_name)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE lower(email) = lower(@email::text);

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: CreateUserStats :exec
INSERT INTO user_stats (user_id) VALUES ($1);

-- name: GetUserStats :one
SELECT * FROM user_stats WHERE user_id = $1;
