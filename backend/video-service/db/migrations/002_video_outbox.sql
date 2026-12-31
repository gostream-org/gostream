-- +goose Up
CREATE TABLE video_outbox (
    id UUID PRIMARY KEY,
    video_id UUID NOT NULL REFERENCES videos(id),
    topic TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ,
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (video_id, topic)
);
CREATE INDEX video_outbox_pending ON video_outbox(next_attempt_at, created_at)
WHERE published_at IS NULL;

-- +goose Down
DROP TABLE video_outbox;
