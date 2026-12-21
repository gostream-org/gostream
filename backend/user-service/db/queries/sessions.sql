-- name: StartSession :exec
WITH account AS (
    INSERT INTO profiles (issuer, subject, display_name)
    VALUES ($1, $2, $3)
    ON CONFLICT (issuer, subject) DO UPDATE SET subject = EXCLUDED.subject
    RETURNING id
)
INSERT INTO sessions (token_hash, profile_id)
SELECT $4, id FROM account;

-- name: SessionProfile :one
SELECT p.id, p.display_name FROM profiles p
JOIN sessions s ON p.id = s.profile_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: EndSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: ClearExpired :exec
DELETE FROM sessions WHERE expires_at <= now();
