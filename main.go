package main

import (
	"http_server/internal/handler"
	"http_server/internal/middleware"
	"http_server/internal/storage"
	"log"
	"net/http"
)

func main() {
	db := storage.New()
	h := handler.New(db)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /shorten", h.Shorten)
	mux.HandleFunc("GET /{id}", h.Redirect)
	wrapped := middleware.Logging(mux)
	log.Println("Server running...")
	log.Fatal(http.ListenAndServe(":8080", wrapped))
}
