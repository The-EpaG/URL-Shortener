package storage

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sync"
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

func TestSQLiteStoragePersistsAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "links.db")

	first := NewSQLiteStorage(path)
	if err := first.Init(); err != nil {
		t.Fatalf("first Init() error: %v", err)
	}
	if err := first.CreateShortURL("abc123", "https://example.com"); err != nil {
		t.Fatalf("CreateShortURL() error: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("first Close() error: %v", err)
	}

	second := NewSQLiteStorage(path)
	if err := second.Init(); err != nil {
		t.Fatalf("second Init() error: %v", err)
	}
	t.Cleanup(func() {
		if err := second.Close(); err != nil {
			t.Errorf("second Close() error: %v", err)
		}
	})

	original, err := second.GetOriginalURL("abc123")
	if err != nil {
		t.Fatalf("GetOriginalURL() error: %v", err)
	}
	if original != "https://example.com" {
		t.Errorf("GetOriginalURL() = %q, want %q", original, "https://example.com")
	}
}

func TestSQLiteStorageConcurrentIncrements(t *testing.T) {
	s := newTestStorage(t)
	if err := s.CreateShortURL("abc123", "https://example.com"); err != nil {
		t.Fatalf("CreateShortURL() error: %v", err)
	}

	const workers = 50
	errCh := make(chan error, workers)
	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.IncrementAccessCount("abc123"); err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Errorf("IncrementAccessCount() error: %v", err)
	}

	shortURL, err := s.GetShortURL("abc123")
	if err != nil {
		t.Fatalf("GetShortURL() error: %v", err)
	}
	if shortURL.AccessCount != workers {
		t.Errorf("AccessCount = %d, want %d", shortURL.AccessCount, workers)
	}
}

func TestSQLiteStorageUsesParameterizedQueries(t *testing.T) {
	s := newTestStorage(t)

	const id = "id'); DROP TABLE urls; --"
	const original = "https://example.com/?q=' OR 1=1 --"

	if err := s.CreateShortURL(id, original); err != nil {
		t.Fatalf("CreateShortURL() error: %v", err)
	}

	stored, err := s.GetShortURL(id)
	if err != nil {
		t.Fatalf("GetShortURL() error: %v", err)
	}
	if stored.Original != original {
		t.Errorf("Original = %q, want %q", stored.Original, original)
	}

	// If the table had been dropped, this insert would fail.
	if err := s.CreateShortURL("other", "https://other.example"); err != nil {
		t.Fatalf("CreateShortURL() after injection attempt error: %v", err)
	}
}

func TestSQLiteStorageRejectsCorruptDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "links.db")
	if err := os.WriteFile(path, []byte("this is not a sqlite database"), 0o600); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}

	s := NewSQLiteStorage(path)
	if err := s.Init(); err == nil {
		t.Fatal("Init() error = nil, want error")
	}
	if err := s.Close(); err != nil {
		t.Errorf("Close() after failed Init() error: %v", err)
	}
}

func TestSQLiteStorageCloseWithoutInit(t *testing.T) {
	s := NewSQLiteStorage("unused.db")
	if err := s.Close(); err != nil {
		t.Errorf("Close() error: %v", err)
	}
}
