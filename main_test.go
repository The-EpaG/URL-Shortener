package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGetenv(t *testing.T) {
	const key = "URL_SHORTENER_TEST_VALUE"

	t.Run("uses fallback when unset", func(t *testing.T) {
		t.Setenv(key, "")
		if got := getenv(key, "fallback"); got != "fallback" {
			t.Errorf("getenv() = %q, want fallback", got)
		}
	})

	t.Run("uses environment value", func(t *testing.T) {
		t.Setenv(key, "value")
		if got := getenv(key, "fallback"); got != "value" {
			t.Errorf("getenv() = %q, want value", got)
		}
	})
}

func TestRunWithContextServesAndShutsDown(t *testing.T) {
	port := freePort(t)
	t.Setenv("PORT", strconv.Itoa(port))
	t.Setenv("DB_PATH", filepath.Join(t.TempDir(), "links.db"))

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- runWithContext(ctx)
	}()

	body := waitForHealth(t, port)
	if !strings.Contains(body, `"status":"ok"`) {
		t.Errorf("health response = %q, want status ok", body)
	}

	cancel()

	select {
	case err := <-errCh:
		if err != nil {
			t.Errorf("runWithContext() error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("runWithContext() did not shut down")
	}
}

func TestRunWithInvalidDatabase(t *testing.T) {
	t.Setenv("PORT", "0")
	t.Setenv("DB_PATH", filepath.Join(t.TempDir(), "missing", "links.db"))

	err := run()
	if err == nil {
		t.Fatal("run() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "initialize storage") {
		t.Errorf("error = %q, want an initialize storage error", err)
	}
}

func freePort(t *testing.T) int {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = listener.Close() }()

	return listener.Addr().(*net.TCPAddr).Port
}

func waitForHealth(t *testing.T, port int) string {
	t.Helper()

	url := fmt.Sprintf("http://127.0.0.1:%d/healthz", port)
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		resp, err := client.Do(req)
		if err != nil {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			t.Fatalf("read health response: %v", readErr)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("health status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
		return string(body)
	}

	t.Fatal("server did not become ready")
	return ""
}
