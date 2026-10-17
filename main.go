package main

import (
	"github.com/chandanyuva/url_shortener/internal/handler"
	"github.com/chandanyuva/url_shortener/internal/middleware"
	"github.com/chandanyuva/url_shortener/internal/storage"
	"log"
	"net/http"
	"os"
)

func main() {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "urls.db"
	}
	db := storage.New(path)
	h := handler.New(db)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /shorten", h.Shorten)
	mux.HandleFunc("GET /{id}", h.Redirect)
	wrapped := middleware.Logging(mux)
	log.Println("Server running...")
	log.Fatal(http.ListenAndServe(":8080", wrapped))
}
