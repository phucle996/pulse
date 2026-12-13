# Pulse (Velda Pack Microservices)

**Pulse** is a five-microservice Go social network built on **Velda Pack** (`velda-pack`), backed by PostgreSQL 16 and Redis 7 via **Velda Edge ETPs** (`pulse-pg` and `pulse-redis`), and an embedded Next.js 15 frontend (`web/`), bundled with a traffic simulator (`cmd/simulator`).

Each microservice compiles from the **same Go source** into either:
- **Velda Wasm Container** (`--target velda-container`): sub-millisecond cold start, isolated linear memory, in-process ETP calls (zero TCP hop between container and `EtpRegistry`).
- **Standalone Native Binary** (`--target standalone`): runs as a regular HTTP service and connects to `pulse-pg` / `pulse-redis` via `velda-pack link` over L4 `VETP` v1 (`velda://` or mTLS `veldas://`).

---

## Microservice Architecture

```text
Velda Edge HTTP Listener (:8090)
 ├── /                          --> pulse-web.wasm    (embedded pre-gzipped Next.js 15 SPA)
 ├── /api/social/auth/*         --> pulse-auth.wasm   (register, login, HS256 JWT, profiles, follow graph)
 ├── /api/social/feed*,         --> pulse-feed.wasm   (feed, prefetch, posts, likes, comments, delete)
 │   /api/social/posts*
 ├── /api/social/search*        --> pulse-search.wasm (PostgreSQL GIN FTS, trending tags, Redis cache, fault hook)
 └── /api/social/notifications* --> pulse-notify.wasm (notification inbox, mark-read)
                                        │
                    ┌───────────────────┴───────────────────┐
                    ▼ (in-process ETP)                      ▼ (in-process ETP)
            ETP: pulse-pg (PostgreSQL 16)          ETP: pulse-redis (Redis 7)
```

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

### Deploy to Velda Edge
1. Create ETPs **`pulse-pg`** (`postgres`) and **`pulse-redis`** (`redis`) in Velda Edge Console.
2. Upload `dist/pulse-{web,auth,feed,search,notify}.wasm` and create 5 Containers (`max_fuel: 2000000`; bind `pulse-pg` and `pulse-redis` on the 4 API containers).
3. Create an HTTP Listener (e.g., `pulse-http` on `0.0.0.0:8090`) and 6 L7 Routes mapping each path prefix to its microservice container.
4. Approve, merge, and publish the PR.

### Seed Credentials
Seed users (`alice`, `bob`, `carol`, `dave`, `eve`, `frank`, `grace`, `heidi`) share password `SocialPass2026!`.

### Traffic Simulator
```bash
go run ./cmd/simulator --gateway http://192.168.122.10:8090 --rps 20 --duration 30s --workers 8
```
