package storage

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

func newTestStorage(t *testing.T) *SQLiteStorage {
	t.Helper()

	s := NewSQLiteStorage(filepath.Join(t.TempDir(), "links.db"))
	if err := s.Init(); err != nil {
		t.Fatalf("Init() error: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close() error: %v", err)
		}
	})
	return s
}

func TestSQLiteStorage(t *testing.T) {
	s := newTestStorage(t)

	if err := s.Ping(); err != nil {
		t.Fatalf("Ping() error: %v", err)
	}

	if err := s.CreateShortURL("abc123", "https://example.com"); err != nil {
		t.Fatalf("CreateShortURL() error: %v", err)
	}

	original, err := s.GetOriginalURL("abc123")
	if err != nil {
		t.Fatalf("GetOriginalURL() error: %v", err)
	}
	if original != "https://example.com" {
		t.Errorf("GetOriginalURL() = %q, want %q", original, "https://example.com")
	}

	shortURL, err := s.GetShortURL("abc123")
	if err != nil {
		t.Fatalf("GetShortURL() error: %v", err)
	}
	if shortURL.ID != "abc123" || shortURL.Original != "https://example.com" || shortURL.AccessCount != 0 {
		t.Errorf("GetShortURL() = %+v, want {ID:abc123 Original:https://example.com AccessCount:0}", shortURL)
	}

	if err := s.IncrementAccessCount("abc123"); err != nil {
		t.Fatalf("IncrementAccessCount() error: %v", err)
	}
	if err := s.IncrementAccessCount("abc123"); err != nil {
		t.Fatalf("IncrementAccessCount() error: %v", err)
	}

	shortURL, err = s.GetShortURL("abc123")
	if err != nil {
		t.Fatalf("GetShortURL() error: %v", err)
	}
	if shortURL.AccessCount != 2 {
		t.Errorf("AccessCount = %d, want 2", shortURL.AccessCount)
	}
}

func TestCreateShortURLIsIdempotent(t *testing.T) {
	s := newTestStorage(t)

	if err := s.CreateShortURL("abc123", "https://example.com"); err != nil {
		t.Fatalf("CreateShortURL() error: %v", err)
	}
	if err := s.CreateShortURL("abc123", "https://different.example"); err != nil {
		t.Fatalf("CreateShortURL() duplicate error: %v", err)
	}

	original, err := s.GetOriginalURL("abc123")
	if err != nil {
		t.Fatalf("GetOriginalURL() error: %v", err)
	}
	if original != "https://example.com" {
		t.Errorf("original URL was overwritten: got %q", original)
	}
}

func TestSQLiteStorageNotFound(t *testing.T) {
	s := newTestStorage(t)

	if _, err := s.GetOriginalURL("missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("GetOriginalURL() error = %v, want sql.ErrNoRows", err)
	}
	if _, err := s.GetShortURL("missing"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("GetShortURL() error = %v, want sql.ErrNoRows", err)
	}
}

func TestSQLiteStorageInMemory(t *testing.T) {
	s := NewSQLiteStorage(":memory:")
	if err := s.Init(); err != nil {
		t.Fatalf("Init() error: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close() error: %v", err)
		}
	})

	if err := s.CreateShortURL("abc123", "https://example.com"); err != nil {
		t.Fatalf("CreateShortURL() error: %v", err)
	}
	if _, err := s.GetShortURL("abc123"); err != nil {
		t.Fatalf("GetShortURL() error: %v", err)
	}
}

func TestSQLiteStorageInitError(t *testing.T) {
	s := NewSQLiteStorage(filepath.Join(t.TempDir(), "missing", "links.db"))
	if err := s.Init(); err == nil {
		t.Fatal("Init() error = nil, want error")
	}
	if err := s.Close(); err != nil {
		t.Errorf("Close() after failed Init() error: %v", err)
	}
}
