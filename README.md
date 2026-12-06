# Pulse

**Pulse** is a five-service Go social network backed by PostgreSQL 16, Redis 7, and an embedded Next.js 15 frontend (`web/`), bundled with a realistic traffic simulator (`cmd/simulator`). It is built to run either standalone or behind an edge API gateway (such as Aurora API Gateway) to exercise JWT auth, caching, compression, weighted load balancing, SSE streaming, fault injection, and multi-hop OTLP/Loki observability.

---

## Services

```text
Client / API Gateway
 ├── /                      --> social-web    (:9100)  [embedded Next.js 15 static export]
 ├── /api/social/auth/*     --> social-auth   (:9101)  [PG auth schema + Redis]
 ├── /api/social/feed*,     --> social-feed   (:9102, :9103 replicas) [PG feed + Redis ZSET]
 │   /api/social/posts*         |-- GET  social-auth/internal/following/{user}
 │                              |-- POST/DELETE social-search/internal/index
 │                              '-> POST social-notify/internal/events
 ├── /api/social/search*    --> social-search (:9104)  [PG search GIN FTS + Redis]
 └── /api/social/notific.*  --> social-notify (:9105)  [PG notify + Redis Pub/Sub + SSE]
```

| Service | Default Port(s) | Storage / Cache | Responsibility |
| --- | --- | --- | --- |
| `social-web` | `:9100` | Embedded static FS (`internal/web/static`) | Serves Pulse Next.js 15 SPA with immutable asset caching |
| `social-auth` | `:9101` | PostgreSQL `auth` + Redis | Registration, bcrypt login, HS256 JWT issuance, profiles, follow graph |
| `social-feed` | `:9102`, `:9103` | PostgreSQL `feed` + Redis ZSET/cards | Pre-ranked timeline, prefetch pagination, posts, likes, comments |
| `social-search` | `:9104` | PostgreSQL `search` (`tsvector` + GIN) + Redis | Ranked full-text search, trending tags, fault injection (`q=boom`/`timeout`) |
| `social-notify` | `:9105` | PostgreSQL `notify` + Redis Pub/Sub | Notification inbox, mark-read, distributed SSE stream |

---

## Quick Start

**Prerequisites:** Go `1.26+` (`go.mod`), PostgreSQL 16, Redis 7 (optional — pass `--redis-addr ""` to run without Redis), Node.js `22+` (only if rebuilding the UI).

### 1. Start all services in one process

Starts `web-1` (`:9100`), `auth-1` (`:9101`), `feed-1` (`:9102`), `feed-2` (`:9103`), `search-1` (`:9104`), and `notify-1` (`:9105`):

```bash
go run . \
  --postgres-dsn "postgres://pulse:pulse_prod_pg_2026@127.0.0.1:5432/pulse_social?sslmode=disable" \
  --redis-addr "127.0.0.1:6379" \
  --tempo-url "http://127.0.0.1:4318" \
  --loki-url "http://127.0.0.1:3100"
```

### 2. Or run each microservice as an isolated OS process

```bash
go run . --service web    --port 9100 --instance web-1
go run . --service notify --port 9105 --instance notify-1
go run . --service search --port 9104 --instance search-1
go run . --service auth   --port 9101 --instance auth-1
go run . --service feed   --port 9102 --instance feed-1
go run . --service feed   --port 9103 --instance feed-2
```

### 3. Rebuild the embedded Next.js UI (optional)

```bash
cd web
npm install
npm run sync   # builds static export into web/out and syncs to internal/web/static
```

For local UI development with hot reload on `:3001`: `cd web && npm run dev`.

### 4. Run the traffic simulator

```bash
go run ./cmd/simulator --gateway http://127.0.0.1:8081 --rps 20 --duration 30s --workers 8
```

Seed accounts (`alice`, `bob`, `carol`, ... 20 users) share password `SocialPass2026!`.

### 5. Run tests

```bash
go test -race ./...
```

---

## Configuration

All flags can be set via CLI flags or environment variables:

| Flag | Environment Variable | Default | Purpose |
| --- | --- | --- | --- |
| `--service` | `SOCIAL_SERVICE` | `all` | `all`, `web`, `auth`, `feed`, `search`, or `notify` |
| `--bind` | `SOCIAL_BIND` | `0.0.0.0` | Listen interface |
| `--port` | — | `0` (service default) | Override listen port in single-service mode |
| `--instance` | `SOCIAL_INSTANCE` | `<service>-1` | Instance/replica label (`X-Social-Replica`, traces, logs) |
| `--postgres-dsn` | `SOCIAL_POSTGRES_DSN` | `postgres://pulse:...@127.0.0.1:5432/pulse_social?sslmode=disable` | PostgreSQL connection string |
| `--redis-addr` | `SOCIAL_REDIS_ADDR` | `127.0.0.1:6379` | Redis address (empty string disables Redis) |
| `--tempo-url` | `SOCIAL_TEMPO_URL` | `""` | OTLP/HTTP Tempo base URL (`/v1/traces` appended automatically) |
| `--loki-url` | `SOCIAL_LOKI_URL` | `""` | Loki base URL (`/loki/api/v1/push` appended automatically) |
| `--jwt-secret` | `SOCIAL_JWT_SECRET` | `aurora-social-prod-jwt-secret-2026` | HS256 signing key (minimum 16 bytes) |
| `--auth-url` | `SOCIAL_AUTH_URL` | `http://127.0.0.1:9101` | Internal `social-auth` base URL |
| `--search-url` | `SOCIAL_SEARCH_URL` | `http://127.0.0.1:9104` | Internal `social-search` base URL |
| `--notify-url` | `SOCIAL_NOTIFY_URL` | `http://127.0.0.1:9105` | Internal `social-notify` base URL |

---

## Repository Layout

```text
pulse/
├── main.go                 # Multi-service launcher & graceful shutdown (SIGINT/SIGTERM)
├── cmd/simulator/          # Open-loop mixed-workload & attack traffic generator
├── internal/
│   ├── auth/               # Users, bcrypt login, HS256 JWT, follow graph
│   ├── feed/               # Posts, likes, comments, Redis background ranker & prefetch
│   ├── search/             # PostgreSQL GIN full-text search, trending tags, fault hooks
│   ├── notify/             # Notification inbox, Redis Pub/Sub fanout, SSE stream
│   ├── web/                # Embedded Next.js static export server (go:embed all:static)
│   └── platform/           # Shared Postgres pool, Redis client, HTTP/JWT helpers, OTLP/Loki
└── web/                    # Next.js 15 + React 19 + Tailwind CSS 4 + Framer Motion UI
```

## Documentation

- [ARCHITECTURE.md](ARCHITECTURE.md) — Schema isolation, Redis ranking & Pub/Sub topology, auth boundary, and multi-hop tracing/logging internals.
- [API.md](API.md) — Public HTTP API, internal RPC contract, cache headers, fault injection, and traffic simulator distribution.
