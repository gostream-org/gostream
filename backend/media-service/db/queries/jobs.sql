-- name: EnsureMediaJob :exec
INSERT INTO media_jobs (video_id, source_event_id)
VALUES (sqlc.arg(video_id), sqlc.arg(source_event_id))
ON CONFLICT (video_id) DO NOTHING;

-- name: LockMediaJob :one
SELECT source_event_id, result
FROM media_jobs
WHERE video_id = sqlc.arg(video_id)
FOR UPDATE;

-- name: CompleteMediaJob :exec
UPDATE media_jobs
SET result = sqlc.arg(result), completed_at = now()
WHERE video_id = sqlc.arg(video_id);
