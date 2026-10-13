package storage

import (
	"math/rand"
	"sync"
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
	mu sync.RWMutex
	m  map[string]string
}

func New() *Store {
	return &Store{m: make(map[string]string)}
}

func (s *Store) Get(id string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[id]
	return v, ok
}

// Create stores longURL under a fresh unique 6-char ID.
// Non-idempotent: same URL twice -> two different IDs
func (s *Store) Create(longURL string) string {
	for {
		id := generateID(6)
		s.mu.RLock()
		_, exists := s.m[id]
		s.mu.RUnlock()
		if exists {
			continue
		}
		s.mu.Lock()
		// Double-check under write lock: another goroutine may have taken id.
		if _, taken := s.m[id]; taken {
			s.mu.Unlock()
			continue
		}
		s.m[id] = longURL
		s.mu.Unlock()
		return id
	}
}
