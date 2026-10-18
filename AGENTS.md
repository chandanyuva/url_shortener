# Agent Reference - Go HTTP Server Learning

## Goal
Learn building a Go HTTP server in Go from first principles via a practical URL Shortener project.
Use Express.js as mental reference. Don't build a complex server upfront - incremental, hands-on.

## Current State
- `main.go` (~64 lines) - wiring: `storage.New(path)` (`DB_PATH` env, fallback `"urls.db"`) + `handler.New(db)` + `NewServeMux` + `middleware.Logging(mux)` + explicit `http.Server` timeouts (ReadHeader 5s / Read 10s / Write 10s / Idle 60s) + `PORT` env (fallback `"8080"`) + graceful shutdown (`signal.NotifyContext` SIGINT/SIGTERM -> `srv.Shutdown` 5s -> `db.Close`)
- `internal/storage/sqlite.go` - `package storage`, `Store{db}` + `New(path)/Get/Create/Close` (non-idempotent, unique ID per POST), unexported `charset`/`generateID`
- `internal/handler/handler.go` - `package handler`, `Handler{Store}` + `New` + `Health/Shorten/Redirect` methods, unexported `writeJSON`/`validateURL`; `Shorten` caps body via `http.MaxBytesReader` (const `maxBodyBytes = 8<<10`) -> 413 on overflow; `writeJSON` logs `Encode` errors
- `internal/middleware/logger.go` - `package middleware`, `Logging(next)` wrapper
- Tests: `internal/{storage,handler,middleware}/*_test.go` + `main_test.go` - stdlib `testing` + `httptest`, temp-dir SQLite per test, no test framework
- `go.mod` - Go 1.27.1, `module github.com/chandanyuva/url_shortener`, dep `modernc.org/sqlite v1.60.1` for file persistence

## Constraints / Preferences
- **HARD RULE: Do NOT write/edit code in this project until user explicitly says "write code" or "you can code"** - Only guide, explain, review. User writes all code.
- **HARD RULE: Never `git commit` until user explicitly says to commit** - Stage commits still required (e.g., `feat: stage 1 mux & health`), but only when the user instructs it. Verify with `git log --oneline` and `git status` clean after.
- Split done (stage 6, manual): `main.go` wiring + `internal/storage|handler|middleware` - keep packages thin, no cycles (`handler -> storage` only)
- Stdlib + `modernc.org/sqlite` for persistence (`net/http`, `sync`, `encoding/json`, `math/rand`, `net/url`, `database/sql`) - no chi/gin/frameworks
- Persistence: `urls.db` SQLite file in repo root via `modernc.org/sqlite`, gitignored (`*.db*`)
- Short ID: 6-char base62 via `math/rand`
- Container: single-stage `golang:1.27-alpine` Dockerfile (`go build` baked, `HEALTHCHECK`) + `docker-compose.yml` (named volume `urls-data` at `/data`, `DB_PATH=/data/urls.db`) - verified healthy, DB persisted across restart
- Hardening (stage 10): `http.Server` timeouts + `PORT` env + graceful shutdown in `main.go`; 8 KiB request body cap -> 413 (`http.MaxBytesReader`) in `handler.Shorten`; `writeJSON` logs encode errors (marshal-first 500 variant deferred)
- Tests: agent writes them, user reads/understands (user does not write test code); `t.Log` at key points in every test (visible with `go test -v`)

## Docker Optimization (future - NOT used yet)
Current live image is single-stage (`FROM golang:1.27-alpine` + `go build`, toolchain baked in, ~800MB).
Optimization target - multi-stage, smaller, non-root:

```dockerfile
FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/url_shortener .

FROM alpine:latest
RUN adduser -D -u 10001 app \
 && mkdir -p /data \
 && chown app:app /data
COPY --from=builder /out/url_shortener /usr/local/bin/url_shortener
USER app
WORKDIR /data
ENV DB_PATH=/data/urls.db
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["url_shortener"]
```

Improvements over current: multi-stage (binary only in final image, ~15-25MB vs ~800MB), `CGO_ENABLED=0`
static binary (works because `modernc.org/sqlite` is pure Go), `-ldflags "-s -w"` (strip symbols/debug),
`COPY go.mod go.sum` + `go mod download` dep-cache layer, non-root `app` user + `chown /data` (named
volume inherits ownership), `WORKDIR /data` + exec-form `ENTRYPOINT`.
Also consider: pin `alpine:3.x` instead of `latest`, `--mount=type=cache` for module/build cache,
`.dockerignore` `**/*_test.go`, distroless/scratch base.

## Project Spec: Simple URL Shortener
- `POST /shorten` Body: `{"url":"https://example.com"}` -> Response: 201 `{"short_url":"http://localhost:8080/Ab3x9"}`
- `POST /shorten` body over 8 KiB -> 413 `{"error":"request body too large"}`
- `GET /{id}` -> 302 Redirect to original URL, 404 if not found
- `GET /health` -> 200 `{"status":"ok"}`

## Express -> Go Mapping
| Express | Go |
|---------|----|
| `app = express()` | `mux := http.NewServeMux()` |
| `app.use(express.json())` | `json.NewDecoder(r.Body).Decode()` |
| `app.get('/users/:id')` | `mux.HandleFunc("GET /{id}", handler)` + `r.PathValue("id")` |
| `req.body / req.params / req.query` | `r.Body / r.PathValue() / r.URL.Query()` |
| `res.json() / res.redirect()` | `writeJSON() / http.Redirect()` |
| `app.use(middleware)` | `func(next http.Handler) http.Handler` |

## Learning Path
1. Mux & Health - explicit `NewServeMux`, `GET /health`
2. State & Helpers - `map + sync.RWMutex`, `writeJSON`, `generateID`
3. POST /shorten - JSON decode, url validation, store
4. GET /{id} - PathValue, redirect, 404
5. Middleware - loggingMiddleware wrapping mux
6. Split (manual) - 6a storage, 6b handlers, 6c middleware + thin main
7. Persistence (drop-in) - `urls.db` SQLite file via `modernc.org/sqlite`, `Store{db}` drop-in replacement for `Store{mu,m}`
8. Testing - stdlib `testing` + `httptest`, table-driven `t.Run` subtests, `t.Log`, `t.TempDir()` isolation
9. Containerization - single-stage `Dockerfile` + `docker-compose.yml`, named volume, healthcheck, `DB_PATH` env
10. Hardening - `http.Server` timeouts + `PORT` env, graceful shutdown (`signal.NotifyContext` + `srv.Shutdown` + `db.Close`), 8 KiB request body cap (413), `writeJSON` encode-error logging

## Verification
- **Primary:** `gofmt -l . && go vet ./... && go test -race -count=1 ./...` - all green (15 test funcs / 30 runs)
- **Manual smoke (running server):** `curl http://localhost:8080/health` -> 200
- `curl -X POST localhost:8080/shorten -H 'Content-Type: application/json' -d '{"url":"https://example.com"}'` -> 201
- `curl -v http://localhost:8080/{id}` -> 302 Location
- `PORT=9000 go run .` -> "Server running on :9000"
- Ctrl-C / SIGTERM -> "shutting down..." then "server stopped" (exit 0)
- oversized POST body (>8 KiB) -> 413
- `go run -race .` - no data race (now covered by `go test -race`)
- **Container:** `docker compose up --build -d` -> `docker compose ps` shows `healthy` -> curl health/shorten -> `docker compose restart` -> `GET /{id}` still 302 (volume persisted) -> `docker compose down`
