package storage

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestNewReturnsError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist", "test.db")
	s, err := New(missing)
	t.Log("New(", missing, ") ->", s, err)
	if err == nil {
		s.Close()
		t.Fatal("New() = nil error for a path in a nonexistent directory")
	}
}

func TestConcurrentCreate(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	const workers = 50
	var wg sync.WaitGroup
	ids := make(chan string, workers)
	var mu sync.Mutex
	errs := map[string]int{}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := s.Create(ctx, "https://example.com")
			if err != nil {
				mu.Lock()
				errs[err.Error()]++
				mu.Unlock()
				return
			}
			ids <- id
		}()
	}
	wg.Wait()
	close(ids)

	for msg, n := range errs {
		t.Logf("%d x Create failed: %s", n, msg)
	}
	ok := 0
	unique := make(map[string]bool, workers)
	for id := range ids {
		ok++
		unique[id] = true
	}
	t.Logf("workers=%d ok=%d unique=%d errors=%d", workers, ok, len(unique), workers-ok)
	if len(errs) > 0 {
		t.Errorf("concurrent Create: %d/%d failed: %v", workers-ok, workers, errs)
	}
	if len(unique) != workers {
		t.Errorf("unique ids = %d, want %d", len(unique), workers)
	}
}

func TestCreateCanceledContext(t *testing.T) {
	s := newTestStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := s.Create(ctx, "https://example.com")
	t.Log("Create with canceled ctx ->", err)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestCreateGetRoundtrip(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	id, err := s.Create(ctx, "https://example.com")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := s.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get(%q): %v", id, err)
	}
	if got != "https://example.com" {
		t.Errorf("Get(%q) = %q, want %q", id, got, "https://example.com")
	}
}

func TestGenerateID(t *testing.T) {
	const rounds = 1000
	first := generateID(6)
	t.Log("sample id:", first)

	for i := 0; i < rounds; i++ {
		id := generateID(6)
		if len(id) != 6 {
			t.Fatalf("generateID(6) = %q (%d chars), want 6", id, len(id))
		}
		for _, c := range id {
			if !strings.ContainsRune(charset, c) {
				t.Fatalf("id %q contains %q outside charset", id, c)
			}
		}
	}
	t.Logf("checked %d ids: length 6, charset-only", rounds)
}

func TestGenerateIDUnique(t *testing.T) {
	const rounds = 1000
	seen := make(map[string]bool, rounds)
	for i := 0; i < rounds; i++ {
		seen[generateID(6)] = true
	}
	if len(seen) != rounds {
		t.Errorf("expected %d unique ids, got %d", rounds, len(seen))
		return
	}
	t.Logf("all %d ids unique (62^6 ≈ 5.7e10 space)", rounds)
}

func TestCreateNonIdempotent(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	id1, err := s.Create(ctx, "https://example.com")
	if err != nil {
		t.Fatalf("Create #1: %v", err)
	}
	id2, err := s.Create(ctx, "https://example.com")
	if err != nil {
		t.Fatalf("Create #2: %v", err)
	}
	t.Log("id1:", id1, "id2:", id2)
	if id1 == id2 {
		t.Errorf("same URL twice -> same id %q; spec: unique id per POST", id1)
	}
}

func TestGetNotFound(t *testing.T) {
	s := newTestStore(t)
	got, err := s.Get(context.Background(), "zzzzzz")
	t.Logf("Get(\"zzzzzz\") = (%q, %v)", got, err)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("Get(zzzzzz) error = %v, want ErrNotFound", err)
	}
	if got != "" {
		t.Errorf("value = %q, want empty on miss", got)
	}
}

func TestGetAfterOtherCreates(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	idA, err := s.Create(ctx, "https://a.example")
	if err != nil {
		t.Fatalf("Create A: %v", err)
	}
	idB, err := s.Create(ctx, "https://b.example")
	if err != nil {
		t.Fatalf("Create B: %v", err)
	}
	t.Log("idA:", idA, "idB:", idB)

	gotA, errA := s.Get(ctx, idA)
	gotB, errB := s.Get(ctx, idB)
	t.Log("A:", gotA, errA, "| B:", gotB, errB)

	if errA != nil || errB != nil {
		t.Fatalf("Get errors: A=%v B=%v", errA, errB)
	}
	if gotA != "https://a.example" {
		t.Errorf("Get(%q) = %q, want %q", idA, gotA, "https://a.example")
	}
	if gotB != "https://b.example" {
		t.Errorf("Get(%q) = %q, want %q", idB, gotB, "https://b.example")
	}
}

func TestPersistenceReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	ctx := context.Background()

	s1, err := New(path)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	id, err := s1.Create(ctx, "https://persist.example")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := s1.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	t.Log("closed store, reopening", path)

	s2, err := New(path)
	if err != nil {
		t.Fatalf("New after reopen: %v", err)
	}
	t.Cleanup(func() { s2.Close() })

	got, err := s2.Get(ctx, id)
	t.Log("after reopen: id", id, "->", got, err)
	if err != nil {
		t.Fatalf("Get(%q) after reopen: %v", id, err)
	}
	if got != "https://persist.example" {
		t.Errorf("after reopen Get = %q, want %q", got, "https://persist.example")
	}
}
