-- +goose Up
ALTER TABLE profiles
    ADD COLUMN public_id UUID NOT NULL DEFAULT gen_random_uuid() UNIQUE;

-- +goose Down
ALTER TABLE profiles DROP COLUMN public_id;
