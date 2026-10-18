package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/chandanyuva/url_shortener/internal/handler"
	"github.com/chandanyuva/url_shortener/internal/middleware"
	"github.com/chandanyuva/url_shortener/internal/storage"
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

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           wrapped,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Println("Server running on", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
