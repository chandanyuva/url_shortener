package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

var (
	store = make(map[string]string)
	mu    sync.RWMutex
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateID(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func ValidateURL(rawURL string) (*url.URL, error) {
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
		return nil, fmt.Errorf("URL must include a host name (e.g., example.com)")
	}

	// Optional: Block localhost or your own domain to prevent infinite redirect loops
	if u.Hostname() == "localhost" || u.Hostname() == "yourdomain.com" {
		return nil, fmt.Errorf("shortening loops are not allowed")
	}

	return u, nil
}

func handleShorten(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	reqDecoder := json.NewDecoder(r.Body)
	if err := reqDecoder.Decode(&req); err != nil {
		writeJSON(w, 400, map[string]string{"error": "Invalid JSON"})
		return
	}
	if _, err := ValidateURL(req.URL); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	var id string
	for {
		id = generateID(6)
		mu.RLock()
		_, exists := store[id]
		mu.RUnlock()
		if !exists {
			break
		}
	}
	mu.Lock()
	store[id] = req.URL
	mu.Unlock()
	writeJSON(w, 201, map[string]string{"short_url": "http://localhost:8080/" + id})
}

func handleRedirect(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	mu.RLock()
	original, exists := store[id]
	mu.RUnlock()
	if !exists {
		writeJSON(w, 404, map[string]string{"error": "id not in store"})
		return
	}
	http.Redirect(w, r, original, http.StatusFound)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /shorten", handleShorten)
	mux.HandleFunc("GET /{id}", handleRedirect)
	handler := loggingMiddleware(mux)
	log.Println("Server running...")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
