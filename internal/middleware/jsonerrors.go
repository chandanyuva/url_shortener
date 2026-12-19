package middleware

import (
	"net/http"
	"strings"
)

// JSONErrors rewrites ServeMux's default text/plain 404 and 405 bodies into JSON
// so every error response from the API has the same shape.
func JSONErrors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(&jsonErrorWriter{ResponseWriter: w}, r)
	})
}

type jsonErrorWriter struct {
	http.ResponseWriter
	intercept bool
}

func (w *jsonErrorWriter) WriteHeader(status int) {
	isDefaultError := (status == http.StatusNotFound || status == http.StatusMethodNotAllowed) &&
		strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain")
	if !isDefaultError {
		w.ResponseWriter.WriteHeader(status)
		return
	}

	w.intercept = true
	msg := "not found"
	if status == http.StatusMethodNotAllowed {
		msg = "method not allowed"
	}
	w.Header().Set("Content-Type", "application/json")
	w.ResponseWriter.WriteHeader(status)
	_, _ = w.ResponseWriter.Write([]byte(`{"error":"` + msg + `"}` + "\n"))
}

func (w *jsonErrorWriter) Write(b []byte) (int, error) {
	if w.intercept {
		return len(b), nil // drop the text/plain body
	}
	return w.ResponseWriter.Write(b)
}

func (w *jsonErrorWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
