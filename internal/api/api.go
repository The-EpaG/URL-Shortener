package api

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/The-EpaG/URL-Shortener/internal/storage"
)

const (
	// maxRequestBodyBytes limits the amount of data accepted by the API.
	maxRequestBodyBytes = 8 << 10
	// maxURLBytes is a sane upper bound for a URL (browsers use ~2 KB).
	maxURLBytes = 2048
	// idBytes is the number of hash bytes encoded in a short URL id.
	idBytes = 8
)

type API struct {
	storage storage.Storage
}

func NewAPI(s storage.Storage) *API {
	return &API{storage: s}
}

// Routes returns the HTTP handler for the public API.
func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", a.CreateShortURL)
	mux.HandleFunc("GET /healthz", a.HealthCheck)
	mux.HandleFunc("GET /{id}", a.RedirectShortURL)
	return mux
}

func (a *API) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	var data struct {
		OriginalURL string `json:"original_url"`
	}

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBodyBytes))
	if err := dec.Decode(&data); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	// Reject trailing data so the request only contains a single JSON object.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "Request body must contain a single JSON object", http.StatusBadRequest)
		return
	}

	originalURL, err := validateURL(data.OriginalURL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id := generateID(originalURL)

	shortURL, err := a.storage.GetShortURL(id)
	switch {
	case err == nil:
		// The URL was already shortened. Guard against an id collision where
		// a different URL happens to produce the same id.
		if shortURL.Original != originalURL {
			log.Printf("short URL id collision for id=%s", id)
			http.Error(w, "Short URL id collision", http.StatusConflict)
			return
		}
	case errors.Is(err, sql.ErrNoRows):
		if err := a.storage.CreateShortURL(id, originalURL); err != nil {
			log.Printf("failed to create short URL id=%s: %v", id, err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Read the row back so a concurrent request that inserted the same id
		// is handled consistently.
		shortURL, err = a.storage.GetShortURL(id)
		if err != nil {
			log.Printf("failed to read short URL id=%s: %v", id, err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		if shortURL.Original != originalURL {
			log.Printf("short URL id collision for id=%s", id)
			http.Error(w, "Short URL id collision", http.StatusConflict)
			return
		}
	default:
		log.Printf("failed to read short URL id=%s: %v", id, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, shortURL)
	log.Printf("short URL created: id=%s", id)
}

func (a *API) RedirectShortURL(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	originalURL, err := a.storage.GetOriginalURL(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Short URL not found", http.StatusNotFound)
			return
		}
		log.Printf("failed to resolve short URL id=%q: %v", id, err) //nolint:gosec // id is quoted
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if err := a.storage.IncrementAccessCount(id); err != nil {
		log.Printf("failed to update access count for id=%q: %v", id, err) //nolint:gosec // id is quoted
	}

	//nolint:gosec // redirecting is the purpose of the service; the URL is validated as HTTP(S)
	http.Redirect(w, r, originalURL, http.StatusFound)
	log.Printf("short URL redirected: id=%q", id) //nolint:gosec // id is quoted
}

func (a *API) HealthCheck(w http.ResponseWriter, r *http.Request) {
	// Check database connection
	if err := a.storage.Ping(); err != nil {
		log.Printf("health check failed: database ping error: %v", err)
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// validateURL ensures the submitted value is an absolute HTTP(S) URL. Without
// this check the service could be abused as an open redirector for schemes
// such as javascript: or data:.
func validateURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("original_url is required")
	}
	if len(raw) > maxURLBytes {
		return "", errors.New("original_url is too long")
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("original_url is not a valid URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("original_url must use http or https")
	}
	if parsed.Host == "" {
		return "", errors.New("original_url must include a host")
	}

	return raw, nil
}

// generateID returns a deterministic, 64-bit identifier for a URL.
func generateID(originalURL string) string {
	sum := sha256.Sum256([]byte(originalURL))
	return hex.EncodeToString(sum[:idBytes])
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("failed to write JSON response: %v", err)
	}
}
