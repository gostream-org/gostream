-- +goose Up
CREATE TABLE gateway_sessions (
    token_hash BYTEA PRIMARY KEY,
    credentials BYTEA NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (now() + interval '30 minutes')
);
CREATE INDEX gateway_session_expiry ON gateway_sessions(expires_at);

-- +goose Down
DROP TABLE gateway_sessions;
