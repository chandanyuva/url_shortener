package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/chandanyuva/url_shortener/internal/storage"
)

const maxBodyBytes = 8 << 10 // 8 KiB request body cap

type Handler struct {
	Store *storage.Store
}

func New(s *storage.Store) *Handler {
	return &Handler{Store: s}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writeJSON: encode %T: %v", data, err)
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

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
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
		writeJSON(w, 400, map[string]string{"error": "Invalid JSON"})
		return
	}
	if _, err := validateURL(req.URL); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	id, err := h.Store.Create(req.URL)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to store URL"})
		return
	}
	writeJSON(w, 201, map[string]string{"short_url": "http://localhost:8080/" + id})
}
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	original, err := h.Store.Get(id)
	if errors.Is(err, storage.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "id not in store"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to look up id"})
		return
	}
	http.Redirect(w, r, original, http.StatusFound)
}
