-- name: GetProfileByIdentity :one
SELECT id, issuer, subject, display_name, created_at
FROM profiles
WHERE issuer = $1 AND subject = $2;

-- name: CreateProfile :exec
INSERT INTO profiles (issuer, subject, display_name) VALUES ($1, $2, $3)
ON CONFLICT (issuer, subject) DO NOTHING;
