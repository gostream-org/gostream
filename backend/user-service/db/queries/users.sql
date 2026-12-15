-- name: CreateUser :one
INSERT INTO users (display_name, email, password_hash) VALUES ($1, $2, $3) RETURNING *;

-- name: UserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3);

-- name: UserBySession :one
SELECT users.* FROM users JOIN sessions ON sessions.user_id = users.id
WHERE sessions.token_hash = $1 AND sessions.expires_at > now();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= now();
