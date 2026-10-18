package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chandanyuva/url_shortener/internal/storage"
)

func newTestHandler(t *testing.T) *Handler {
	t.Helper()
	return New(storage.New(filepath.Join(t.TempDir(), "test.db")))
}

func TestValidateURL(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantErr bool
	}{
		{"valid https", "https://example.com", false},
		{"valid http with path and query", "http://example.com/path?q=1", false},
		{"no scheme", "example.com", true},
		{"wrong scheme", "ftp://example.com", true},
		{"no host", "/just-a-path", true},
		{"localhost blocked", "http://localhost:8080", true},
		{"yourdomain blocked", "http://yourdomain.com", true},
		{"not a url", "not a url", true},
		{"empty", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := validateURL(c.in)
			t.Log("input:", c.in, "-> err:", err)
			if c.wantErr && err == nil {
				t.Errorf("validateURL(%q) = nil error, want error", c.in)
			}
			if !c.wantErr && err != nil {
				t.Errorf("validateURL(%q) = %v, want nil error", c.in, err)
			}
		})
	}
}

func TestHealth(t *testing.T) {
	h := newTestHandler(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	h.Health(rec, req)

	t.Log("status:", rec.Code, "body:", rec.Body.String())
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status field = %q, want ok", body["status"])
	}
}

func TestShorten(t *testing.T) {
	h := newTestHandler(t)

	t.Run("valid url returns 201 with short_url", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(`{"url":"https://example.com"}`))
		h.Shorten(rec, req)
		t.Log("status:", rec.Code, "body:", rec.Body.String())

		if rec.Code != http.StatusCreated {
			t.Errorf("status = %d, want 201", rec.Code)
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("body not JSON: %v", err)
		}
		su := body["short_url"]
		id := strings.TrimPrefix(su, "http://localhost:8080/")
		if id == su || id == "" {
			t.Errorf("short_url = %q, want http://localhost:8080/<id>", su)
		}
	})

	t.Run("invalid json returns 400", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader("not json"))
		h.Shorten(rec, req)
		t.Log("status:", rec.Code, "body:", rec.Body.String())

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Invalid JSON") {
			t.Errorf("body = %q, want mention of Invalid JSON", rec.Body.String())
		}
	})

	t.Run("invalid url returns 400 with reason", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(`{"url":"ftp://example.com"}`))
		h.Shorten(rec, req)
		t.Log("status:", rec.Code, "body:", rec.Body.String())

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "http and https") {
			t.Errorf("body = %q, want mention of http/https", rec.Body.String())
		}
	})

	t.Run("body over limit returns 413", func(t *testing.T) {
		rec := httptest.NewRecorder()
		body := `{"url":"` + strings.Repeat("a", maxBodyBytes) + `"}`
		req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(body))
		h.Shorten(rec, req)
		t.Log("body bytes:", len(body), "cap:", maxBodyBytes, "status:", rec.Code, "body:", rec.Body.String())

		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("status = %d, want 413", rec.Code)
		}
	})
}

func TestRedirect(t *testing.T) {
	h := newTestHandler(t)
	// PathValue is only populated by ServeMux, so route through a real mux.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{id}", h.Redirect)

	t.Run("known id redirects 302", func(t *testing.T) {
		id, err := h.Store.Create("https://example.com")
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		t.Log("created id:", id)

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+id, nil))
		t.Log("status:", rec.Code, "Location:", rec.Header().Get("Location"))

		if rec.Code != http.StatusFound {
			t.Errorf("status = %d, want 302", rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != "https://example.com" {
			t.Errorf("Location = %q, want https://example.com", loc)
		}
	})

	t.Run("unknown id returns 404", func(t *testing.T) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/zzzzzz", nil))
		t.Log("status:", rec.Code, "body:", rec.Body.String())

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}
