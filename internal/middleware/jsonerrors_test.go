package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /bad", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"bad"}`))
	})
	return mux
}

func TestJSONErrorsNotFound(t *testing.T) {
	h := JSONErrors(newTestMux())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))
	t.Log("status:", rec.Code, "content-type:", rec.Header().Get("Content-Type"), "body:", rec.Body.String())

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	if body := rec.Body.String(); body != `{"error":"not found"}`+"\n" {
		t.Errorf("body = %q, want JSON not found", body)
	}
}

func TestJSONErrorsMethodNotAllowed(t *testing.T) {
	h := JSONErrors(newTestMux())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/health", nil))
	t.Log("status:", rec.Code, "content-type:", rec.Header().Get("Content-Type"), "body:", rec.Body.String())

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	if body := rec.Body.String(); body != `{"error":"method not allowed"}`+"\n" {
		t.Errorf("body = %q, want JSON method not allowed", body)
	}
}

func TestJSONErrorsPassesThroughHandlerJSON(t *testing.T) {
	h := JSONErrors(newTestMux())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/bad", nil))
	t.Log("status:", rec.Code, "content-type:", rec.Header().Get("Content-Type"), "body:", rec.Body.String())

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
	if body := rec.Body.String(); body != `{"error":"bad"}` {
		t.Errorf("body = %q, handler JSON should pass through unchanged", body)
	}
}
