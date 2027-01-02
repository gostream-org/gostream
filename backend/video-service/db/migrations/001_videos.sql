-- +goose Up
CREATE TABLE videos (
 id UUID PRIMARY KEY,
 owner_issuer TEXT NOT NULL,
 owner_subject TEXT NOT NULL,
 title TEXT NOT NULL,
 description TEXT NOT NULL,
 category TEXT NOT NULL,
 bucket TEXT NOT NULL,
 video_key TEXT NOT NULL,
 thumbnail_key TEXT NOT NULL,
 status TEXT NOT NULL DEFAULT 'UPLOADED' CHECK (status IN ('UPLOADED')),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX videos_owner ON videos(owner_issuer, owner_subject);
-- +goose Down
DROP TABLE videos;
