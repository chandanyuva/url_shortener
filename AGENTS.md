# Agent Reference - Go HTTP Server Learning

## Goal
Learn building a Go HTTP server in Go from first principles via a practical URL Shortener project.
Use Express.js as mental reference. Don't build a complex server upfront - incremental, hands-on.

## Current State
- `main.go:1-14` - simple `http.HandleFunc("/", ...)` + `http.ListenAndServe(":8080", nil)`
- `go.mod:3` - Go 1.27.1, stdlib only

## Constraints / Preferences
- **HARD RULE: Do NOT write/edit code in this project until user explicitly says "write code" or "you can code"** - Only guide, explain, review. User writes all code.
- **HARD RULE: Every stage must be git committed** - After completing each Learning Path stage, create a git commit (e.g., `feat: stage 1 mux & health`). No stage is considered done without a commit. Verify with `git log --oneline` and `git status` clean.
- Single file for now (`main.go`) - don't split to `internal/` until it hurts (~150 lines)
- Stdlib only (`net/http`, `sync`, `encoding/json`, `math/rand`, `net/url`) - no chi/gin/frameworks
- In-memory only - no persistence for now
- Short ID: 6-char base62 via `math/rand`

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

## Verification
- `curl http://localhost:8080/health` -> 200
- `curl -X POST :8080/shorten -H 'Content-Type: application/json' -d '{"url":"https://example.com"}'` -> 201
- `curl -v http://localhost:8080/{id}` -> 302 Location
- `go run -race .` - no data race
