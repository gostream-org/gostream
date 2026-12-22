-- name: ListUploads :many
SELECT id, title FROM uploads
WHERE profile_id = $1
ORDER BY created_at DESC, id DESC;
