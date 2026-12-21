-- name: GetProfileByIdentity :one
SELECT id, issuer, subject, display_name, created_at
FROM profiles
WHERE issuer = $1 AND subject = $2;
