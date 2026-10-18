package storage

import (
	"database/sql"
	"errors"
	"fmt"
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

var ErrNotFound = errors.New("url not found")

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

func (s *Store) Get(id string) (string, error) {
	var longURL string
	err := s.db.QueryRow("SELECT long_url FROM urls WHERE id = ?", id).Scan(&longURL)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get %q: %w", id, err)
	}
	return longURL, nil
}

func isUniqueViolation(err error) bool {
	return strings.Contains(err.Error(), "UNIQUE") || strings.Contains(err.Error(), "PRIMARY")
}

// Create stores longURL under a fresh unique 6-char ID.
// Non-idempotent: same URL twice -> two different IDs
func (s *Store) Create(longURL string) (string, error) {
	for {
		id := generateID(6)
		_, err := s.db.Exec("INSERT INTO urls (id, long_url) VALUES (?,?)", id, longURL)
		if err == nil {
			return id, nil
		}
		if isUniqueViolation(err) {
			continue // collision - try another ID
		}
		return "", fmt.Errorf("create: %w", err)
	}
}

// Close releases the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}
