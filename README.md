# Pulse (Velda Pack Microservices)

**Pulse** is a five-microservice Go social network built on **Velda Pack** (`velda-pack`), backed by PostgreSQL 16 and Redis 7 via **per-service least-privilege Velda Edge ETPs**, and an embedded Next.js 15 frontend (`web/`), bundled with a traffic simulator (`cmd/simulator`).

Each microservice compiles from the **same Go source** into either:
- **Velda Wasm Container** (`--target velda-container`): sub-millisecond cold start, isolated linear memory, in-process ETP calls (zero TCP hop between container and `EtpRegistry`), optional per-request dirty-page wipe (`reset_memory_on_reuse: true`).
- **Standalone Native Binary** (`--target standalone`): runs as a regular HTTP service and connects to ETPs via `velda-pack link` over L4 `VETP` v1 (`velda://` or mTLS `veldas://`).

---

## Strict Ownership & Microservice Architecture

```text
Velda Edge HTTP Listener (:8090)
 ├── /                          --> pulse-web.wasm    (no ETPs, embedded pre-gzipped Next.js 15 SPA)
 ├── /api/social/auth/*         --> pulse-auth.wasm   (ETP: pulse-pg-auth; env: JWT_SECRET [vseal:v1])
 ├── /api/social/feed*,         --> pulse-feed.wasm   (ETPs: pulse-pg-feed, pulse-redis-feed; env: JWT_SECRET [vseal:v1])
 │   /api/social/posts*
 ├── /api/social/search*        --> pulse-search.wasm (ETPs: pulse-pg-search [RO], pulse-redis-search)
 └── /api/social/notifications* --> pulse-notify.wasm (ETP: pulse-pg-notify; env: JWT_SECRET [vseal:v1])
```

- **PostgreSQL Schema Ownership**: Each service binds its own role-scoped ETP (`pulse-pg-auth`, `pulse-pg-feed`, `pulse-pg-search`, `pulse-pg-notify`). `pulse-search` is strictly read-only on `search.indexed_posts` and cannot access `auth.users` or `notify.notifications`.
- **Redis ACL Isolation**: `pulse-redis-feed` (`~pulse:feed:*`, `~pulse:trending`) and `pulse-redis-search` (`~pulse:search:*`, `~pulse:trending`) authenticate with separate Redis 7 ACL users; unauthenticated `default` user is disabled.
- **Zero Hardcoded Secrets (Fail-Closed)**: `JWT_SECRET` is injected exclusively via container `config.env.JWT_SECRET` (sealed at rest with 3-key `vseal:v1:` and unsealed only in Data Plane RAM). If missing or `< 16` bytes, auth fails closed.

Each service follows a clean layered structure:
- `main.go` — composition root wiring `repo -> service -> handler` and running `app.Run(velda.Container)`
- `handler.go` — HTTP routing, header/param/query parsing, response headers
- `service.go` — business rules, validation, cache-aside orchestration
- `repo.go` — parameterized PostgreSQL & Redis ETP queries

---

## Build

```bash
# Build all 5 Velda Container Wasm artifacts -> dist/pulse-*.wasm
make wasm

# Build all 5 standalone native binaries -> dist/pulse-*-standalone
make standalone
```

### Seed Credentials
Seed users (`alice`, `bob`, `carol`, `dave`, `eve`, `frank`, `grace`, `heidi`) share password `SocialPass2026!`.

### Traffic Simulator
```bash
go run ./cmd/simulator --gateway http://192.168.122.10:8090 --rps 20 --duration 30s --workers 8
```
