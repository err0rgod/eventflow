-- EventFlow schema
-- Run once on the server:
--   psql -U postgres -c "CREATE DATABASE eventflow;"
--   psql -U postgres -d eventflow -f schema.sql

CREATE TABLE users (
    user_id  TEXT PRIMARY KEY,
    name     TEXT NOT NULL,
    password TEXT NOT NULL            -- bcrypt hash, never plain text
);

CREATE TABLE applications (
    id               SERIAL PRIMARY KEY,
    application_name TEXT NOT NULL,   -- display label only
    user_id          TEXT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    app_id           TEXT NOT NULL UNIQUE   -- ingest address: /app/<app_id>
);

CREATE INDEX idx_applications_user ON applications (user_id);

CREATE TABLE webhooks (
    id          SERIAL PRIMARY KEY,
    webhook_url TEXT NOT NULL,        -- subscriber endpoint (public https only)
    app_id      TEXT NOT NULL REFERENCES applications(app_id) ON DELETE CASCADE,
    sign_secret TEXT NOT NULL,        -- per-subscriber HMAC key, shown once
    UNIQUE (webhook_url, app_id)      -- same URL cannot subscribe twice to one app
);

CREATE INDEX idx_webhooks_app ON webhooks (app_id);
