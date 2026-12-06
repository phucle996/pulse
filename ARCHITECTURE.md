# Pulse Architecture

Design boundaries, storage isolation, caching/ranking invariants, and telemetry propagation across the five Pulse microservices.

---

## 1. Storage & Schema Isolation (PostgreSQL 16)

Each stateful service opens its own `pgx/v5` pool (`MaxOpenConns=20`, `MaxIdleConns=8`, `ConnMaxLifetime=30m`, `ConnMaxIdleTime=5m`) via `internal/platform/storage.OpenPostgres` and initializes an isolated PostgreSQL schema (`CREATE SCHEMA IF NOT EXISTS <schema>`):

| Service | Schema | Tables & Key Indexes |
| --- | --- | --- |
| `social-auth` | `auth` | `auth.users`, `auth.follows` (`idx_auth_follows_followee`) |
| `social-feed` | `feed` | `feed.posts` (`idx_feed_posts_created`, `idx_feed_posts_author`), `feed.post_likes`, `feed.comments` (`idx_feed_comments_post`) |
| `social-search` | `search` | `search.indexed_posts` (`idx_search_posts_tsv` GIN index on `search_tsv`) |
| `social-notify` | `notify` | `notify.notifications` (`idx_notify_recipient`) |

Services never query another service's schema directly; cross-domain state flows strictly over internal HTTP RPCs (`/internal/*`).

---

## 2. Caching, Precomputed Ranking & Pub/Sub (Redis 7)

`internal/platform/cache.OpenRedis` configures a `go-redis/v9` pool (`PoolSize=32`, `MinIdleConns=6`, `2s` dial/read/write timeouts). Setting `--redis-addr ""` disables Redis cleanly—every service falls back directly to PostgreSQL without failing startup.

### Feed Precomputation (`internal/feed/ranker.go`)

- **Ranking formula:** `score = created_at_unix + likes * 900 + comments * 1800 + (followed ? 7200 : 0)`.
- **Background ranker:** `StartBackgroundRanker` runs immediately on startup and every `12s`, indexing the 500 most recent posts into Redis sorted sets and card payloads:
  - `feed:ranked:global` — ZSET capped at top 500 posts (`5m` TTL).
  - `feed:ranked:tag:<tag>` — per-tag ZSET capped at top 250 posts (`5m` TTL).
  - `feed:ranked:user:<username>` — personalized timeline cache invalidated on write-through.
  - `post:card:<id>` — serialized post card JSON (`90s` TTL).
- **Write-through consistency:** Creating, liking, commenting on, or deleting a post updates/removes the relevant ZSET members and `post:card:<id>` immediately inside a Redis pipeline.

### Search Cache (`internal/search/service.go`)

- Query results are cached under `search:q:<lower_query>:<limit>` for `15s`.

### Distributed SSE Fanout (`internal/notify/service.go`)

- `StartPubSubListener` subscribes every `social-notify` replica to Redis Pub/Sub channel `social:notify:events`.
- Incoming events from `social-feed` / `social-auth` are persisted to `notify.notifications` and broadcast across replicas so clients connected to any `social-notify` instance receive live SSE frames.

---

## 3. Authentication & Request Bounds (`internal/platform/httpx`)

- **Dual identity resolution (`ResolveUser`):**
  1. **Gateway fast path:** If an edge gateway already verified the token and injected `X-User`, Pulse trusts `X-User` directly (no duplicate signature check).
  2. **Standalone fallback:** Otherwise parses `Authorization: Bearer <token>` as HS256 JWT (`github.com/golang-jwt/jwt/v5`) using `--jwt-secret` and extracts the `sub` claim.
- **Request body bound:** `DecodeJSON` wraps `r.Body` with `io.LimitReader(r.Body, 1 MiB)`.
- **HTTP server timeouts (`main.go`):** `ReadHeaderTimeout=5s`, `IdleTimeout=60s`, graceful drain timeout `5s` on `SIGINT`/`SIGTERM`.

---

## 4. Multi-Hop Tracing & Structured Logging (`internal/platform/telemetry`)

### Distributed Tracing (`otlp.go`)

- **Header contract:**
  - `X-Request-Id`: 32-hex lowercase `traceId` (generated randomly if missing/invalid).
  - `X-Parent-Span-Id`: 16-hex lowercase `parentSpanId`. If absent (first hop behind Aurora API Gateway), `Extract` derives `parentSpanId = traceId[16:32]` to attach directly beneath `aurora-edge`'s root span.
- **Child propagation:** Outbound inter-service RPCs (`social-feed` -> `social-auth`, `social-search`, `social-notify`; `social-auth` -> `social-notify`) call `telemetry.Inject(req, sc)` so Grafana Tempo renders the full multi-process waterfall.
- **Async non-blocking export:** Spans enqueue into a bounded 2,048-item channel and flush in batches via OTLP/HTTP JSON (`POST <tempo-url>/v1/traces`, `2s` timeout); full channel drops spans rather than stalling request handlers.

### Structured Loki Logs (`loki.go`)

- Non-blocking 2,048-entry buffer drained every `400ms` or `64` entries to `POST <loki-url>/loki/api/v1/push` with static stream labels `app="pulse-social"`, `service`, and `instance`. Each JSON log line carries `trace_id`, `method`, `path`, `status`, `latency_ms`, and route metadata (`replica`, `cache_hit`, `rank_source`).

---

## 5. Embedded Frontend (`internal/web` + `web/`)

- `web/` is a Next.js 15 / React 19 / Tailwind CSS 4 / Framer Motion application configured for static export (`web/out`).
- `npm run sync` builds the static bundle and copies it into `internal/web/static/`, which `internal/web/service.go` embeds into the Go binary via `//go:embed all:static`.
- **Cache policy (`handleSPA`):**
  - `/_next/static/*`: `Cache-Control: public, max-age=31536000, immutable`
  - `*.html` (and SPA fallback routes without a file extension): `Cache-Control: no-cache`
  - Other static assets: `Cache-Control: public, max-age=300`
