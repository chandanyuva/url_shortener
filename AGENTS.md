# Agent Reference - Go HTTP Server Learning

## Goal
Learn building a Go HTTP server in Go from first principles via a practical URL Shortener project.
Use Express.js as mental reference. Don't build a complex server upfront - incremental, hands-on.

## Current State
- `main.go` (~21 lines) - wiring only: `storage.New()` + `handler.New(db)` + `NewServeMux` + `middleware.Logging(mux)`
- `internal/storage/sqlite.go` - `package storage`, `Store{db}` + `New(path)/Get/Create/Close` (non-idempotent, unique ID per POST), unexported `charset`/`generateID`
- `internal/handler/handler.go` - `package handler`, `Handler{Store}` + `New` + `Health/Shorten/Redirect` methods, unexported `writeJSON`/`validateURL`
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
- Tests: agent writes them, user reads/understands (user does not write test code); `t.Log` at key points in every test (visible with `go test -v`)

## Project Spec: Simple URL Shortener
- `POST /shorten` Body: `{"url":"https://example.com"}` -> Response: 201 `{"short_url":"http://localhost:8080/Ab3x9"}`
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

## Verification
- **Primary:** `gofmt -l . && go vet ./... && go test -race -count=1 ./...` - all green (16 tests)
- **Manual smoke (running server):** `curl http://localhost:8080/health` -> 200
- `curl -X POST localhost:8080/shorten -H 'Content-Type: application/json' -d '{"url":"https://example.com"}'` -> 201
- `curl -v http://localhost:8080/{id}` -> 302 Location
- `go run -race .` - no data race (now covered by `go test -race`)
