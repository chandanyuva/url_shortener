package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chandanyuva/url_shortener/internal/handler"
	"github.com/chandanyuva/url_shortener/internal/middleware"
	"github.com/chandanyuva/url_shortener/internal/storage"
)

// newTestServer mirrors main()'s wiring but on a temp SQLite file so tests
// never touch the developer's urls.db.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	db, err := storage.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("storage.New: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	h := handler.New(db)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /shorten", h.Shorten)
	mux.HandleFunc("GET /{id}", h.Redirect)
	srv := httptest.NewServer(middleware.Logging(middleware.JSONErrors(mux)))
	t.Cleanup(srv.Close)
	return srv
}

// postJSON sends body to path and returns status + decoded JSON object.
func postJSON(t *testing.T, srv *httptest.Server, path, body string) (int, map[string]string) {
	t.Helper()
	resp, err := http.Post(srv.URL+path, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal %q: %v", raw, err)
	}
	return resp.StatusCode, m
}

func TestFullCycle(t *testing.T) {
	srv := newTestServer(t)

	// 1. health -> 200 {"status":"ok"}
	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	t.Log("health:", resp.StatusCode, strings.TrimSpace(string(raw)))
	if resp.StatusCode != http.StatusOK {
		t.Errorf("health status = %d, want 200", resp.StatusCode)
	}
	if !strings.Contains(string(raw), `"ok"`) {
		t.Errorf("health body = %q, want status ok", raw)
	}

	// 2. shorten -> 201 + short_url
	status, body := postJSON(t, srv, "/shorten", `{"url":"https://example.com"}`)
	su := body["short_url"]
	id := strings.TrimPrefix(su, srv.URL+"/")
	t.Log("shorten:", status, su)
	if status != http.StatusCreated {
		t.Errorf("shorten status = %d, want 201", status)
	}
	if id == su || id == "" {
		t.Fatalf("unexpected short_url %q", su)
	}

	// 3. GET /{id} -> 302 with correct Location.
	// Default client follows redirects; ErrUseLastResponse stops at the 302.
	noredirect := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err = noredirect.Get(srv.URL + "/" + id)
	if err != nil {
		t.Fatalf("GET /%s: %v", id, err)
	}
	resp.Body.Close()
	loc := resp.Header.Get("Location")
	t.Log("redirect:", resp.StatusCode, loc)
	if resp.StatusCode != http.StatusFound {
		t.Errorf("status = %d, want 302", resp.StatusCode)
	}
	if loc != "https://example.com" {
		t.Errorf("Location = %q, want https://example.com", loc)
	}

	// 4. unknown id -> 404
	resp, err = noredirect.Get(srv.URL + "/zzzzzz")
	if err != nil {
		t.Fatalf("GET /zzzzzz: %v", err)
	}
	resp.Body.Close()
	t.Log("unknown id:", resp.StatusCode)
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", resp.StatusCode)
	}
}

func TestNonIdempotentViaHTTP(t *testing.T) {
	srv := newTestServer(t)

	_, body1 := postJSON(t, srv, "/shorten", `{"url":"https://example.com"}`)
	_, body2 := postJSON(t, srv, "/shorten", `{"url":"https://example.com"}`)

	id1 := strings.TrimPrefix(body1["short_url"], srv.URL+"/")
	id2 := strings.TrimPrefix(body2["short_url"], srv.URL+"/")
	t.Log("id1:", id1, "id2:", id2)

	if id1 == id2 {
		t.Errorf("two POSTs of same URL returned same id %q - want unique per POST", id1)
	}
}

func TestJSONErrorResponses(t *testing.T) {
	srv := newTestServer(t)

	cases := []struct {
		name     string
		method   string
		path     string
		want     int
		wantBody string
	}{
		{"unknown path", http.MethodGet, "/a/b", http.StatusNotFound, "not found"},
		{"method not allowed", http.MethodPost, "/health", http.StatusMethodNotAllowed, "method not allowed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req, err := http.NewRequest(c.method, srv.URL+c.path, nil)
			if err != nil {
				t.Fatalf("NewRequest: %v", err)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("%s %s: %v", c.method, c.path, err)
			}
			defer resp.Body.Close()
			raw, _ := io.ReadAll(resp.Body)
			t.Log(c.method, c.path, "->", resp.StatusCode, resp.Header.Get("Content-Type"), strings.TrimSpace(string(raw)))

			if resp.StatusCode != c.want {
				t.Errorf("status = %d, want %d", resp.StatusCode, c.want)
			}
			if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			if !strings.Contains(string(raw), c.wantBody) {
				t.Errorf("body = %q, want mention of %q", raw, c.wantBody)
			}
		})
	}
}
