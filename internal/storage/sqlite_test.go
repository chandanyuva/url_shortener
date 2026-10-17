package storage

import (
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
	id := s.Create("https://example.com")
	got, ok := s.Get(id)
	if !ok {
		t.Fatalf("Get(%q) not found", id)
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
	id1 := s.Create("https://example.com")
	id2 := s.Create("https://example.com")
	t.Log("id1:", id1, "id2:", id2)
	if id1 == id2 {
		t.Errorf("same URL twice -> same id %q; spec: unique id per POST", id1)
	}
}

func TestGetNotFound(t *testing.T) {
	s := newTestStore(t)
	got, ok := s.Get("zzzzzz")
	t.Logf("Get(\"zzzzzz\") = (%q, %v)", got, ok)
	if ok {
		t.Errorf("empty store reported found for %q", "zzzzzz")
	}
	if got != "" {
		t.Errorf("value = %q, want empty on miss", got)
	}
}

func TestGetAfterOtherCreates(t *testing.T) {
	s := newTestStore(t)
	idA := s.Create("https://a.example")
	idB := s.Create("https://b.example")
	t.Log("idA:", idA, "idB:", idB)

	gotA, okA := s.Get(idA)
	gotB, okB := s.Get(idB)
	t.Log("A:", gotA, okA, "| B:", gotB, okB)

	if !okA || !okB {
		t.Fatalf("missing entry: A=%v B=%v", okA, okB)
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
	id := s1.Create("https://persist.example")
	if err := s1.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	t.Log("closed store, reopening", path)

	s2 := New(path)
	got, ok := s2.Get(id)
	t.Log("after reopen: id", id, "->", got, ok)

	if !ok {
		t.Fatalf("Get(%q) after reopen: not found - data not persisted", id)
	}
	if got != "https://persist.example" {
		t.Errorf("after reopen Get = %q, want %q", got, "https://persist.example")
	}
}
