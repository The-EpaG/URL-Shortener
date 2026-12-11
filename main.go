package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/The-EpaG/URL-Shortener/internal/api"
	"github.com/The-EpaG/URL-Shortener/internal/storage"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	return runWithContext(context.Background())
}

func runWithContext(parent context.Context) error {
	port := getenv("PORT", "8080")
	dbPath := getenv("DB_PATH", "./links.db")

	s := storage.NewSQLiteStorage(dbPath)
	if err := s.Init(); err != nil {
		return fmt.Errorf("initialize storage: %w", err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			log.Printf("failed to close storage: %v", err)
		}
	}()

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           api.NewAPI(s).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(parent, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	log.Printf("server started on :%s (version %s)", port, version)

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		log.Println("shutting down server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
