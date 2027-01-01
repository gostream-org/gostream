-- +goose Up
CREATE TABLE media_jobs (
    video_id UUID PRIMARY KEY,
    source_event_id UUID NOT NULL UNIQUE,
    result JSONB,
    completed_at TIMESTAMPTZ
);
-- +goose Down
DROP TABLE media_jobs;
