package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"

	_ "modernc.org/sqlite"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// createAttempts bounds the ID-collision retry loop in Create.
const createAttempts = 5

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

// New opens (or creates) the SQLite database at path and ensures the schema.
func New(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open %q: %w", path, err)
	}
	if _, err := db.Exec("CREATE TABLE IF NOT EXISTS urls(id TEXT PRIMARY KEY, long_url TEXT NOT NULL)"); err != nil {
		db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Get(ctx context.Context, id string) (string, error) {
	var longURL string
	err := s.db.QueryRowContext(ctx, "SELECT long_url FROM urls WHERE id = ?", id).Scan(&longURL)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get %q: %w", id, err)
	}
	return longURL, nil
}

// Create stores longURL under a fresh unique 6-char ID.
// Non-idempotent: same URL twice -> two different IDs.
func (s *Store) Create(ctx context.Context, longURL string) (string, error) {
	for attempt := 1; attempt <= createAttempts; attempt++ {
		id := generateID(6)
		res, err := s.db.ExecContext(ctx,
			"INSERT INTO urls (id, long_url) VALUES (?, ?) ON CONFLICT(id) DO NOTHING",
			id, longURL)
		if err != nil {
			return "", fmt.Errorf("create: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return "", fmt.Errorf("create: rows affected: %w", err)
		}
		if n == 1 {
			return id, nil
		}
		// n == 0: ID collision, try another one.
	}
	return "", fmt.Errorf("create: no free id after %d attempts", createAttempts)
}

// Ping reports whether the database is reachable.
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// Close releases the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}
