-- name: UploadEventMatches :one
SELECT EXISTS (
    SELECT 1
    FROM videos v
    JOIN video_outbox o ON o.video_id = v.id
    WHERE v.id = sqlc.arg(video_id)
      AND v.bucket = sqlc.arg(bucket)
      AND o.id = sqlc.arg(source_event_id)
);

-- name: RecordProcessedEvent :execrows
INSERT INTO processed_events (event_id, video_id)
VALUES (sqlc.arg(event_id), sqlc.arg(video_id))
ON CONFLICT DO NOTHING;

-- name: CompleteVideoProcessing :exec
UPDATE videos
SET status = sqlc.arg(status),
    playlist_key = NULLIF(sqlc.arg(playlist_key)::text, '')
WHERE id = sqlc.arg(video_id) AND status = 'UPLOADED';
