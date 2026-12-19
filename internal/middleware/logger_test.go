package middleware

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestLoggingPassThrough(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Test", "1")
		w.WriteHeader(http.StatusTeapot)
		w.Write([]byte("hello"))
	})
	wrapped := Logging(inner)

	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/teapot", nil))

	t.Log("status:", rec.Code, "X-Test:", rec.Header().Get("X-Test"), "body:", rec.Body.String())
	if rec.Code != http.StatusTeapot {
		t.Errorf("status = %d, want 418", rec.Code)
	}
	if rec.Header().Get("X-Test") != "1" {
		t.Errorf("X-Test header lost - middleware mutated response")
	}
	if rec.Body.String() != "hello" {
		t.Errorf("body = %q, want hello", rec.Body.String())
	}
}

func TestLoggingLogsRequest(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	wrapped := Logging(inner)
	wrapped.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/foo", nil))

	out := buf.String()
	t.Log("captured log:", strings.TrimSpace(out))
	if !strings.Contains(out, "GET") {
		t.Errorf("log missing method GET: %q", out)
	}
	if !strings.Contains(out, "/foo") {
		t.Errorf("log missing path /foo: %q", out)
	}
	if !strings.Contains(out, "200") {
		t.Errorf("log missing status 200: %q", out)
	}
	if !strings.Contains(out, "0B") {
		t.Errorf("log missing body size 0B: %q", out)
	}
}

func TestLoggingCapturesStatusAndBytes(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		w.Write([]byte("hello"))
	})
	Logging(inner).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/tea", nil))

	out := buf.String()
	t.Log("captured log:", strings.TrimSpace(out))
	if !strings.Contains(out, "418") {
		t.Errorf("log missing status 418: %q", out)
	}
	if !strings.Contains(out, "5B") {
		t.Errorf("log missing body size 5B: %q", out)
	}
}
