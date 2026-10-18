package storage

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	return New(filepath.Join(t.TempDir(), "test.db"))
}

func TestCreateGetRoundtrip(t *testing.T) {
	s := newTestStore(t)
	id, err := s.Create("https://example.com")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := s.Get(id)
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
	id1, err := s.Create("https://example.com")
	if err != nil {
		t.Fatalf("Create #1: %v", err)
	}
	id2, err := s.Create("https://example.com")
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
	got, err := s.Get("zzzzzz")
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
	idA, err := s.Create("https://a.example")
	if err != nil {
		t.Fatalf("Create A: %v", err)
	}
	idB, err := s.Create("https://b.example")
	if err != nil {
		t.Fatalf("Create B: %v", err)
	}
	t.Log("idA:", idA, "idB:", idB)

	gotA, errA := s.Get(idA)
	gotB, errB := s.Get(idB)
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

	s1 := New(path)
	id, err := s1.Create("https://persist.example")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := s1.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	t.Log("closed store, reopening", path)

	s2 := New(path)
	got, err := s2.Get(id)
	t.Log("after reopen: id", id, "->", got, err)
	if err != nil {
		t.Fatalf("Get(%q) after reopen: %v", id, err)
	}
	if got != "https://persist.example" {
		t.Errorf("after reopen Get = %q, want %q", got, "https://persist.example")
	}
}
