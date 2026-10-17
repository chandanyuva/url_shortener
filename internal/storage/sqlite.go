package storage

import (
	"database/sql"
	"log"
	"math/rand"
	"strings"

	_ "modernc.org/sqlite"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateID(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

type Store struct {
	db *sql.DB
}

func New(path string) *Store {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec("CREATE TABLE IF NOT EXISTS urls(id TEXT PRIMARY KEY, long_url TEXT NOT NULL)")
	if err != nil {
		log.Fatal(err)
	}
	return &Store{db: db}
}

func (s *Store) Get(id string) (string, bool) {
	var longURL string
	err := s.db.QueryRow("SELECT long_url FROM urls WHERE id = ?", id).Scan(&longURL)
	if err == sql.ErrNoRows {
		return "", false
	}
	if err != nil {
		log.Fatal(err)
	}
	return longURL, true
}

// Create stores longURL under a fresh unique 6-char ID.
// Non-idempotent: same URL twice -> two different IDs
func (s *Store) Create(longURL string) string {
	for {
		id := generateID(6)
		_, err := s.db.Exec("INSERT INTO urls (id, long_url) VALUES (?,?)", id, longURL)
		if err == nil {
			return id
		}
		if strings.Contains(err.Error(), "UNIQUE") || strings.Contains(err.Error(), "PRIMARY") {
			continue // collision - another ID
		}
		log.Fatal(err)
	}
}

// Close releases the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}
