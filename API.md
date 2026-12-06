# Pulse API & Simulator Reference

Complete HTTP API, internal RPC surface, response headers, and traffic simulator workload profile.

---

## 1. Public Endpoints

Every service also exposes `GET /healthz`, returning `{"status":"ok","service":"...","instance":"...","time":"..."}`.

### `social-web` (`:9100`)

| Method & Path | Auth | Behavior |
| --- | --- | --- |
| `GET /` (and SPA paths) | Public | Serves embedded Next.js 15 static export; falls back to `index.html` for extensionless client routes |

### `social-auth` (`:9101`)

| Method & Path | Auth | Behavior |
| --- | --- | --- |
| `POST /api/social/auth/register` | Public | Creates user (bcrypt password hash) and issues HS256 JWT |
| `POST /api/social/auth/login` | Public | Validates credentials and returns `{"token": "<jwt>", ...}` |
| `GET /api/social/auth/me` | Required | Returns authenticated user's profile |
| `PATCH /api/social/auth/me` | Required | Updates authenticated user's profile metadata |
| `GET /api/social/auth/users` | Optional | Lists users |
| `GET /api/social/auth/users/{username}` | Optional | Returns user profile and follower/following counts |
| `POST /api/social/auth/users/{username}/follow` | Required | Toggles follow relation and fires `POST social-notify/internal/events` |

### `social-feed` (`:9102`, `:9103`)

All feed responses include `X-Social-Replica: <instance>` and `Vary: Accept-Encoding, Authorization`.

| Method & Path | Auth | Query Params & Cache Behavior |
| --- | --- | --- |
| `GET /api/social/feed` | Optional | `limit` (1–50, default 15), `offset` (default 0), `tag`, `author`. Returns `Cache-Control: public, max-age=8` (anonymous) or `private, max-age=4` (authenticated) |
| `GET /api/social/feed/prefetch` | Optional | `cursor`, `limit`, `tag` — preloads next timeline page for infinite scroll |
| `GET /api/social/posts/{id}` | Optional | Returns post details and comments |
| `POST /api/social/posts` | Required | Creates post, updates Redis ranker, indexes via `social-search`, emits notifications |
| `POST /api/social/posts/{id}/like` | Required | Toggles like, updates Redis rank score, notifies author via `social-notify` |
| `POST /api/social/posts/{id}/comments` | Required | Appends comment, updates rank score, notifies author via `social-notify` |
| `DELETE /api/social/posts/{id}` | Required | Deletes post, removes from Redis ranker, sends `DELETE social-search/internal/index/{id}` |

### `social-search` (`:9104`)

| Method & Path | Auth | Behavior & Fault Injection |
| --- | --- | --- |
| `GET /api/social/search` | Public | Required `q`, optional `limit` (1–50, default 20). Cached in Redis for `15s`. **Fault hook:** `q=boom` or `q=timeout` sleeps `15ms`, records an error span (`search.fault_injected`), and returns `503 Service Unavailable` |
| `GET /api/social/search/trending` | Public | Returns trending tags ranked from indexed posts |

### `social-notify` (`:9105`)

| Method & Path | Auth | Behavior |
| --- | --- | --- |
| `GET /api/social/notifications` | Required | `limit` (1–50, default 20). Returns notification inbox via PostgreSQL CTE |
| `POST /api/social/notifications/read` | Required | Marks user's notifications as read |
| `GET /api/social/notifications/stream` | Required | Long-lived Server-Sent Events (`text/event-stream`) fed by Redis Pub/Sub channel `social:notify:events` |

---

## 2. Internal Inter-Service RPCs

These routes are intended for cluster-internal traffic only and should not be exposed publicly through the API gateway:

| Method & Path | Owner | Caller(s) | Purpose |
| --- | --- | --- | --- |
| `GET /internal/following/{username}` | `social-auth` | `social-feed` | Fetches followed usernames for personalized ranking boost |
| `POST /internal/index` | `social-search` | `social-feed` | Upserts post content into `search.indexed_posts` (`tsvector` GIN) |
| `DELETE /internal/index/{id}` | `social-search` | `social-feed` | Removes deleted post from search index |
| `POST /internal/events` | `social-notify` | `social-auth`, `social-feed` | Persists notification and publishes to `social:notify:events` |

---

## 3. Traffic Simulator (`cmd/simulator`)

`cmd/simulator/main.go` authenticates 8 seed users (`alice`..`heidi` with password `SocialPass2026!`) against `<gateway>/api/social/auth/login`, then dispatches an open-loop mixed workload and prints a JSON summary (`status_codes`, `replicas`, `cache_states`, `encodings`, `p50`/`p95`/`p99` ms):

| Flag | Default | Description |
| --- | --- | --- |
| `--gateway` | `http://127.0.0.1:8081` | Target API gateway base URL |
| `--rps` | `15` | Target requests per second |
| `--duration` | `30s` | Total run duration (`0` = run until `SIGINT`/`SIGTERM`) |
| `--workers` | `8` | Concurrent worker goroutines |

### Workload Mix

| Share | Endpoint / Scenario | Purpose |
| ---: | --- | --- |
| `22%` | `GET /api/social/feed?limit=15&offset={0,15,30}` (`zstd, gzip`) | Anonymous cacheable timeline + compression |
| `16%` | `GET /api/social/feed/prefetch?cursor={15,30,45}&limit=15` | Authenticated prefetch + weighted replica balance |
| `10%` | `GET /api/social/posts/{1..120}` | Post detail lookup |
| `10%` | `GET /api/social/search?q=<term>` | Full-text search & Redis hit/miss path |
| `6%` | `GET /api/social/search/trending` | Trending tag aggregation |
| `10%` | `POST /api/social/posts/{1..120}/like` | Write-through rank update + notify fanout |
| `7%` | `POST /api/social/posts/{1..120}/comments` | Comment write + notify fanout |
| `3%` | `POST /api/social/posts` | Multi-hop write (`feed` -> `search` + `notify`) |
| `8%` | `GET /api/social/notifications?limit=10` | Authenticated inbox read |
| `3%` | `POST /api/social/auth/users/{target}/follow` | Follow graph toggle + notify event |
| `2%` | Invalid Bearer JWT (`invalid.jwt.signature`) | Exercises gateway edge `401` rejection |
| `2%` | SQLi query (`?q=union%20select%201,2,3--`) | Exercises gateway WAF `403` rejection |
| `1%` | Fault query (`GET /api/social/search?q=boom`) | Exercises upstream `503` error tracing |
