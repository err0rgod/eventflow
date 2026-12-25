# EventFlow

A webhook delivery platform. A customer gets an ingest URL, subscribers
register their own URLs on it, and every POST to the ingest URL is
delivered, signed, to each subscriber.

## How it works

```
customer                EventFlow                        subscriber
   |  POST /app/<appId>     |                                 |
   |----------------------->|  enqueue one task per subscriber |
   |  200 (immediately)     |------------------+               |
   |                        |                  v               |
   |                        |  worker: signed POST ----------->|
   |                        |          (retry on failure)      |
```

1. A user signs up and logs in. Login sets a signed session cookie.
2. The user creates an **application** and gets back a random `app_id`.
   The ingest URL is `POST /app/<app_id>`. The id is unguessable and is
   the only credential needed to publish.
3. The user subscribes a **webhook URL** to the application. Each
   subscription gets its own signing secret, returned exactly once.
4. When an event is published, one task per subscriber is queued in
   Redis (Asynq). A worker sends each delivery as a POST signed per
   the Standard Webhooks spec (`webhook-id`, `webhook-timestamp`,
   `webhook-signature`). Failed deliveries retry with backoff, up to
   five times.

## Stack

- Go + Gin — HTTP API
- PostgreSQL (pgx pool) — users, applications, webhooks
- Redis + Asynq — delivery queue and retries
- standard-webhooks — HMAC-SHA256 delivery signatures
- Single-file static frontend in `static/index.html` (no build step)

## Layout

| Path | Purpose |
|------|---------|
| `cmd/main.go` | Entry point: DB, Redis, worker, HTTP server |
| `database/` | Postgres access (`database.go`) and the Asynq enqueue client (`redis.go`) |
| `deliver/` | Signed delivery (`send.go`) and the Asynq worker (`worker.go`) |
| `internal/` | Router (`server.go`) and handlers (`handlers.go`) |
| `internal/auth/` | Signup and login |
| `static/` | Frontend |
| `webhook/` | Legacy demo verifier, not part of the product flow |

## API

| Route | Auth | Body | Purpose |
|-------|------|------|---------|
| `POST /signup` | none | `{user_id, name, password}` | Create account |
| `POST /login` | none | `{user_id, password}` | Log in, sets session cookie |
| `POST /add` | session | `{application}` | Create app, returns `appId` |
| `POST /addwh` | session | `{webhook, app_id}` | Subscribe URL, returns `sign` secret once |
| `POST /app/:appId` | none | any JSON | Publish event to all subscribers |

Webhook URLs must be public `https`. Localhost, loopback, and private
IP hosts are rejected.

## Run

```
# needs Postgres at postgres://postgres:root@localhost:5432/eventflow
# needs Redis at localhost:6379, e.g.:
docker run -p 6379:6379 redis

go run ./cmd
```

The server listens on `:8001` and serves the UI at `/`.

## Before deploying

- Move the session signing key (hardcoded in `internal/server.go`) and
  the database URL to environment variables.
- The `webhooks` table needs a `sign_secret` column; rows created
  before signing was added must be recreated.
- Delivery signing secrets are stored in plain text. Acceptable for
  HMAC keys (they are not human passwords), but restrict DB access.
