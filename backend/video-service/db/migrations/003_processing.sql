-- +goose Up
ALTER TABLE videos DROP CONSTRAINT videos_status_check;
ALTER TABLE videos ADD CONSTRAINT videos_status_check CHECK (status IN ('UPLOADED','READY','FAILED'));
ALTER TABLE videos ADD COLUMN playlist_key TEXT;
CREATE TABLE processed_events (event_id UUID PRIMARY KEY, video_id UUID NOT NULL REFERENCES videos(id));
-- +goose Down
DROP TABLE processed_events;
ALTER TABLE videos DROP COLUMN playlist_key;
UPDATE videos SET status='UPLOADED' WHERE status IN ('READY','FAILED');
ALTER TABLE videos DROP CONSTRAINT videos_status_check;
ALTER TABLE videos ADD CONSTRAINT videos_status_check CHECK (status='UPLOADED');
