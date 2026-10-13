package main

import (
	"http_server/internal/handler"
	"http_server/internal/storage"
	"log"
	"net/http"
	"time"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	db := storage.New()
	h := handler.New(db)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /shorten", h.Shorten)
	mux.HandleFunc("GET /{id}", h.Redirect)
	wrapped := loggingMiddleware(mux)
	log.Println("Server running...")
	log.Fatal(http.ListenAndServe(":8080", wrapped))
}
