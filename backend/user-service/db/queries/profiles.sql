-- name: GetProfileByIdentity :one
SELECT public_id::text AS public_id, display_name, id
FROM profiles
WHERE issuer = $1 AND subject = $2;

-- name: CreateProfile :exec
INSERT INTO profiles (issuer, subject, display_name) VALUES ($1, $2, $3)
ON CONFLICT (issuer, subject) DO NOTHING;

-- name: UpdateDisplayName :one
UPDATE profiles SET display_name = $1
WHERE issuer = $2 AND subject = $3
RETURNING display_name;
