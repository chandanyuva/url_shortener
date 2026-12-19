package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/chandanyuva/url_shortener/internal/storage"
)

const (
	maxBodyBytes      = 8 << 10         // 8 KiB request body cap
	healthPingTimeout = 2 * time.Second // /health DB ping budget
)

type Handler struct {
	Store *storage.Store
}

func New(s *storage.Store) *Handler {
	return &Handler{Store: s}
}

// writeJSON marshals first so an encode failure can still return a 500.
func writeJSON(w http.ResponseWriter, status int, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		log.Printf("writeJSON: marshal %T: %v", data, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"internal server error"}` + "\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(append(b, '\n')); err != nil {
		log.Printf("writeJSON: write %T: %v", data, err)
	}
}

func validateURL(rawURL string) (*url.URL, error) {
	// 1. Parse the URL strictly
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL format: %w", err)
	}

	// 2. Ensure it has a scheme (http or https)
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("only http and https schemes are allowed")
	}

	// 3. Ensure it has a valid hostname (ParseRequestURI allows "/path" which has no host)
	if u.Host == "" {
		return nil, fmt.Errorf("URL must include a host name (e.g. example.com)")
	}
	// Optional: Block localhost or your own domain to prevent infinite redirect loops
	if u.Hostname() == "localhost" || u.Hostname() == "yourdomain.com" {
		return nil, fmt.Errorf("shortening loops are not allowed")
	}
	return u, nil
}

// isJSON reports whether the Content-Type header is application/json.
func isJSON(contentType string) bool {
	mt, _, err := mime.ParseMediaType(contentType)
	return err == nil && mt == "application/json"
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthPingTimeout)
	defer cancel()
	if err := h.Store.Ping(ctx); err != nil {
		log.Printf("health: ping: %v", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "database unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	if !isJSON(r.Header.Get("Content-Type")) {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "unsupported media type: want application/json"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var req struct {
		URL string `json:"url"`
	}
	reqDecoder := json.NewDecoder(r.Body)
	if err := reqDecoder.Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "request body too large"})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON"})
		return
	}
	if err := reqDecoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON: unexpected data after body"})
		return
	}
	if _, err := validateURL(req.URL); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	id, err := h.Store.Create(r.Context(), req.URL)
	if err != nil {
		log.Printf("shorten: create: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to store URL"})
		return
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	shortURL := scheme + "://" + r.Host + "/" + id
	writeJSON(w, http.StatusCreated, map[string]string{"short_url": shortURL})
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	original, err := h.Store.Get(r.Context(), id)
	if errors.Is(err, storage.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "id not in store"})
		return
	}
	if err != nil {
		log.Printf("redirect: get %q: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to look up id"})
		return
	}
	http.Redirect(w, r, original, http.StatusFound)
}
