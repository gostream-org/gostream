-- +goose Up
CREATE TABLE IF NOT EXISTS uploads (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    profile_id BIGINT NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    title TEXT NOT NULL CHECK (btrim(title) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS uploads_by_profile ON uploads(profile_id, created_at DESC, id DESC);

-- +goose Down
DROP TABLE uploads;
