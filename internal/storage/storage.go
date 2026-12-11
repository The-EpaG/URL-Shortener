package storage

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type ShortURL struct {
	ID          string `json:"id"`
	Original    string `json:"original"`
	AccessCount int    `json:"access_count"`
}

type Storage interface {
	Init() error
	CreateShortURL(id, originalURL string) error
	GetOriginalURL(id string) (string, error)
	IncrementAccessCount(id string) error
	Ping() error
	GetShortURL(id string) (*ShortURL, error)
}

type SQLiteStorage struct {
	db   *sql.DB
	path string
}

func NewSQLiteStorage(path string) *SQLiteStorage {
	return &SQLiteStorage{path: path}
}

func (s *SQLiteStorage) Init() error {
	log.Default().Println("Initializing database...")

	// SQLite only supports a single writer. Limiting the pool to one
	// connection avoids "database is locked" errors. WAL and a busy timeout
	// further improve reliability under concurrent requests.
	dsn := s.path
	if dsn != ":memory:" {
		dsn = "file:" + dsn + "?_busy_timeout=5000&_journal_mode=WAL&_foreign_keys=on"
	}

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return err
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS urls (
		id TEXT PRIMARY KEY,
		original_url TEXT NOT NULL,
		access_count INTEGER NOT NULL DEFAULT 0
	);`

	if _, err := db.Exec(createTableSQL); err != nil {
		_ = db.Close()
		return err
	}

	s.db = db

	log.Default().Println("Database initialized successfully.")
	return nil
}

func (s *SQLiteStorage) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// CreateShortURL stores a new short URL. If the id already exists the insert
// is ignored, which makes concurrent creation of the same URL safe.
func (s *SQLiteStorage) CreateShortURL(id, originalURL string) error {
	_, err := s.db.Exec(
		"INSERT INTO urls(id, original_url) VALUES(?, ?) ON CONFLICT(id) DO NOTHING",
		id, originalURL,
	)
	return err
}

func (s *SQLiteStorage) GetOriginalURL(id string) (string, error) {
	var originalURL string
	err := s.db.QueryRow("SELECT original_url FROM urls WHERE id = ?", id).Scan(&originalURL)
	return originalURL, err
}

func (s *SQLiteStorage) IncrementAccessCount(id string) error {
	_, err := s.db.Exec("UPDATE urls SET access_count = access_count + 1 WHERE id = ?", id)
	return err
}

func (s *SQLiteStorage) GetShortURL(id string) (*ShortURL, error) {
	var originalURL string
	var accessCount int
	err := s.db.QueryRow("SELECT original_url, access_count FROM urls WHERE id = ?", id).
		Scan(&originalURL, &accessCount)
	if err != nil {
		return nil, err
	}
	return &ShortURL{ID: id, Original: originalURL, AccessCount: accessCount}, nil
}

func (s *SQLiteStorage) Ping() error {
	return s.db.Ping()
}
