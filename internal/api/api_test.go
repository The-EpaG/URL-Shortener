package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/The-EpaG/URL-Shortener/internal/storage"
)

type fakeStorage struct {
	mu        sync.Mutex
	urls      map[string]*storage.ShortURL
	getErr    error
	createErr error
	incErr    error
	pingErr   error
}

func newFakeStorage() *fakeStorage {
	return &fakeStorage{urls: make(map[string]*storage.ShortURL)}
}

func (f *fakeStorage) Init() error { return nil }

func (f *fakeStorage) CreateShortURL(id, originalURL string) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.urls[id]; !exists {
		f.urls[id] = &storage.ShortURL{ID: id, Original: originalURL}
	}
	return nil
}

func (f *fakeStorage) GetOriginalURL(id string) (string, error) {
	if f.getErr != nil {
		return "", f.getErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if url, ok := f.urls[id]; ok {
		return url.Original, nil
	}
	return "", sql.ErrNoRows
}

func (f *fakeStorage) IncrementAccessCount(id string) error {
	if f.incErr != nil {
		return f.incErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if url, ok := f.urls[id]; ok {
		url.AccessCount++
	}
	return nil
}

func (f *fakeStorage) Ping() error { return f.pingErr }

func (f *fakeStorage) GetShortURL(id string) (*storage.ShortURL, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if url, ok := f.urls[id]; ok {
		copied := *url
		return &copied, nil
	}
	return nil, sql.ErrNoRows
}

func (f *fakeStorage) seed(id, originalURL string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.urls[id] = &storage.ShortURL{ID: id, Original: originalURL}
}

func (f *fakeStorage) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.urls)
}

func doRequest(t *testing.T, store storage.Storage, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	NewAPI(store).Routes().ServeHTTP(rec, req)
	return rec
}

func TestCreateShortURL(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{name: "valid", body: `{"original_url":"https://example.com/path?q=1"}`, wantStatus: http.StatusOK},
		{name: "valid without path", body: `{"original_url":"http://example.com"}`, wantStatus: http.StatusOK},
		{name: "invalid json", body: `{`, wantStatus: http.StatusBadRequest},
		{name: "trailing json", body: `{"original_url":"https://example.com"} {}`, wantStatus: http.StatusBadRequest},
		{name: "missing url", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "empty url", body: `{"original_url":"   "}`, wantStatus: http.StatusBadRequest},
		{name: "relative url", body: `{"original_url":"/relative"}`, wantStatus: http.StatusBadRequest},
		{name: "javascript scheme", body: `{"original_url":"javascript:alert(1)"}`, wantStatus: http.StatusBadRequest},
		{name: "data scheme", body: `{"original_url":"data:text/html,hello"}`, wantStatus: http.StatusBadRequest},
		{name: "ftp scheme", body: `{"original_url":"ftp://example.com/file"}`, wantStatus: http.StatusBadRequest},
		{name: "missing host", body: `{"original_url":"https://"}`, wantStatus: http.StatusBadRequest},
		{
			name:       "body too large",
			body:       `{"original_url":"https://example.com/` + strings.Repeat("a", maxRequestBodyBytes) + `"}`,
			wantStatus: http.StatusRequestEntityTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newFakeStorage()
			rec := doRequest(t, store, http.MethodPost, "/shorten", tt.body)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %q)", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestCreateShortURLResponse(t *testing.T) {
	const originalURL = "https://example.com/path"
	store := newFakeStorage()

	rec := doRequest(t, store, http.MethodPost, "/shorten", `{"original_url":"`+originalURL+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got storage.ShortURL
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != generateID(originalURL) {
		t.Errorf("id = %q, want %q", got.ID, generateID(originalURL))
	}
	if got.Original != originalURL {
		t.Errorf("original = %q, want %q", got.Original, originalURL)
	}
	if got.AccessCount != 0 {
		t.Errorf("access count = %d, want 0", got.AccessCount)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("content type = %q, want application/json", ct)
	}
}

func TestCreateShortURLIsIdempotent(t *testing.T) {
	store := newFakeStorage()
	const body = `{"original_url":"https://example.com"}`

	first := doRequest(t, store, http.MethodPost, "/shorten", body)
	second := doRequest(t, store, http.MethodPost, "/shorten", body)

	if first.Code != http.StatusOK || second.Code != http.StatusOK {
		t.Fatalf("statuses = %d and %d, want both 200", first.Code, second.Code)
	}
	if store.count() != 1 {
		t.Errorf("stored URLs = %d, want 1", store.count())
	}
}

func TestCreateShortURLCollision(t *testing.T) {
	store := newFakeStorage()
	const originalURL = "https://example.com"
	store.seed(generateID(originalURL), "https://different.example")

	rec := doRequest(t, store, http.MethodPost, "/shorten", `{"original_url":"`+originalURL+`"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusConflict)
	}
}

func TestCreateShortURLStorageErrors(t *testing.T) {
	t.Run("read error", func(t *testing.T) {
		store := newFakeStorage()
		store.getErr = errors.New("boom")

		rec := doRequest(t, store, http.MethodPost, "/shorten", `{"original_url":"https://example.com"}`)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("create error", func(t *testing.T) {
		store := newFakeStorage()
		store.createErr = errors.New("boom")

		rec := doRequest(t, store, http.MethodPost, "/shorten", `{"original_url":"https://example.com"}`)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}

func TestRedirectShortURL(t *testing.T) {
	store := newFakeStorage()
	store.seed("abc123", "https://example.com/target")

	rec := doRequest(t, store, http.MethodGet, "/abc123", "")
	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if location := rec.Header().Get("Location"); location != "https://example.com/target" {
		t.Errorf("location = %q, want %q", location, "https://example.com/target")
	}

	store.mu.Lock()
	count := store.urls["abc123"].AccessCount
	store.mu.Unlock()
	if count != 1 {
		t.Errorf("access count = %d, want 1", count)
	}
}

func TestRedirectShortURLNotFound(t *testing.T) {
	rec := doRequest(t, newFakeStorage(), http.MethodGet, "/missing", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestRedirectShortURLStorageError(t *testing.T) {
	store := newFakeStorage()
	store.getErr = errors.New("boom")

	rec := doRequest(t, store, http.MethodGet, "/anything", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestRedirectShortURLIncrementErrorStillRedirects(t *testing.T) {
	store := newFakeStorage()
	store.seed("abc123", "https://example.com")
	store.incErr = errors.New("boom")

	rec := doRequest(t, store, http.MethodGet, "/abc123", "")
	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
}

func TestHealthCheck(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		rec := doRequest(t, newFakeStorage(), http.MethodGet, "/healthz", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}

		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if body["status"] != "ok" {
			t.Errorf("status = %q, want ok", body["status"])
		}
	})

	t.Run("database error", func(t *testing.T) {
		store := newFakeStorage()
		store.pingErr = errors.New("boom")

		rec := doRequest(t, store, http.MethodGet, "/healthz", "")
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}

func TestMethodNotAllowed(t *testing.T) {
	tests := []struct {
		method string
		target string
	}{
		{method: http.MethodPost, target: "/healthz"},
		{method: http.MethodPut, target: "/shorten"},
		{method: http.MethodDelete, target: "/abc123"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.target, func(t *testing.T) {
			rec := doRequest(t, newFakeStorage(), tt.method, tt.target, "")
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
			}
		})
	}
}

func TestGenerateID(t *testing.T) {
	first := generateID("https://example.com")
	second := generateID("https://example.com")
	other := generateID("https://other.example")

	if first != second {
		t.Errorf("generateID is not deterministic: %q != %q", first, second)
	}
	if first == other {
		t.Errorf("generateID returned the same id for different URLs: %q", first)
	}
	if len(first) != 16 {
		t.Errorf("id length = %d, want 16", len(first))
	}
	if strings.Trim(first, "0123456789abcdef") != "" {
		t.Errorf("id %q is not lowercase hex", first)
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "https", input: "https://example.com", want: "https://example.com"},
		{name: "http", input: "http://example.com", want: "http://example.com"},
		{name: "trims space", input: "  https://example.com  ", want: "https://example.com"},
		{name: "empty", input: "", wantErr: true},
		{name: "relative", input: "/path", wantErr: true},
		{name: "javascript", input: "javascript:alert(1)", wantErr: true},
		{name: "too long", input: "https://example.com/" + strings.Repeat("a", maxURLBytes), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateURL(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("validateURL(%q) = %q, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateURL(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("validateURL(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

type failingReadBackStorage struct {
	*fakeStorage
	getCalls int
}

func (s *failingReadBackStorage) GetShortURL(id string) (*storage.ShortURL, error) {
	s.getCalls++
	if s.getCalls == 2 {
		return nil, errors.New("boom")
	}
	return s.fakeStorage.GetShortURL(id)
}

func TestCreateShortURLReadBackError(t *testing.T) {
	store := &failingReadBackStorage{fakeStorage: newFakeStorage()}

	rec := doRequest(t, store, http.MethodPost, "/shorten", `{"original_url":"https://example.com"}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

type collisionAfterInsertStorage struct {
	*fakeStorage
	getCalls int
}

func (s *collisionAfterInsertStorage) GetShortURL(id string) (*storage.ShortURL, error) {
	s.getCalls++
	if s.getCalls == 1 {
		return nil, sql.ErrNoRows
	}
	return &storage.ShortURL{ID: id, Original: "https://different.example"}, nil
}

func TestCreateShortURLCollisionAfterInsert(t *testing.T) {
	store := &collisionAfterInsertStorage{fakeStorage: newFakeStorage()}

	rec := doRequest(t, store, http.MethodPost, "/shorten", `{"original_url":"https://example.com"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusConflict)
	}
}

func TestRoutesRejectInvalidPaths(t *testing.T) {
	tests := []string{"/", "/one/two"}

	for _, target := range tests {
		t.Run(target, func(t *testing.T) {
			rec := doRequest(t, newFakeStorage(), http.MethodGet, target, "")
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
			}
		})
	}
}

func TestRedirectShortURLIncrementsOnEveryRequest(t *testing.T) {
	store := newFakeStorage()
	store.seed("abc123", "https://example.com")

	for range 3 {
		rec := doRequest(t, store, http.MethodGet, "/abc123", "")
		if rec.Code != http.StatusFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
		}
	}

	store.mu.Lock()
	count := store.urls["abc123"].AccessCount
	store.mu.Unlock()
	if count != 3 {
		t.Errorf("access count = %d, want 3", count)
	}
}
