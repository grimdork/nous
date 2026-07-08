package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/database"
)

func TestCreateUser(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	dsn := "file:" + dbPath + "?cache=shared"

	err := CreateUser("test@example.com", "password123", "admin", "test@example.com", dsn)
	if err != nil {
		t.Fatal(err)
	}

	db, err := database.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	user, err := db.GetUserByEmail("test@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "test@example.com" {
		t.Fatalf("expected test@example.com, got %s", user.Email)
	}
	if user.Role != "admin" {
		t.Fatalf("expected admin role, got %s", user.Role)
	}
}

func TestCreateUserWithEditorRole(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	dsn := "file:" + dbPath + "?cache=shared"

	err := CreateUser("editor@test.com", "pass", "editor", "editor@test.com", dsn)
	if err != nil {
		t.Fatal(err)
	}

	db, err := database.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	user, err := db.GetUserByEmail("editor@test.com")
	if err != nil {
		t.Fatal(err)
	}
	if user.Role != "editor" {
		t.Fatalf("expected editor role, got %s", user.Role)
	}
}

func TestCreateUserEnsuresDefaultSite(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	dsn := "file:" + dbPath + "?cache=shared"

	err := CreateUser("siteowner@test.com", "pass", "admin", "siteowner@test.com", dsn)
	if err != nil {
		t.Fatal(err)
	}

	db, err := database.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	sites, err := db.ListSites()
	if err != nil {
		t.Fatal(err)
	}
	if len(sites) == 0 {
		t.Fatal("expected at least one site")
	}
}

func TestCreateUserWithInvalidDSN(t *testing.T) {
	err := CreateUser("fail@test.com", "pass", "admin", "fail@test.com", "")
	if err == nil {
		t.Fatal("expected error with empty DSN")
	}
}

func TestCreateUserDuplicateEmail(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	dsn := "file:" + dbPath + "?cache=shared"

	err := CreateUser("dup@test.com", "pass", "admin", "dup@test.com", dsn)
	if err != nil {
		t.Fatal(err)
	}

	err = CreateUser("dup@test.com", "other", "editor", "dup@test.com", dsn)
	if err == nil {
		t.Fatal("expected error for duplicate email")
	}
}

func TestServeGracefulShutdown(t *testing.T) {
	cfg := &config.Config{
		Host:          "127.0.0.1",
		Port:          16209,
		DSN:           ":memory:",
		DataDir:       t.TempDir(),
		AdminPath:     "/_admin/",
		SessionTTL:    1440,
		SecureCookies: false,
	}

	db, err := database.Open(cfg.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.RunMigrations()

	errCh := make(chan error, 1)
	go func() {
		errCh <- Serve(cfg, db, "dev")
	}()

	// Wait for server to start
	time.Sleep(100 * time.Millisecond)

	// Verify health endpoint responds
	resp, err := http.Get("http://127.0.0.1:16209/health")
	if err != nil {
		t.Fatalf("health check failed: %s", err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	// Send shutdown signal
	p, _ := os.FindProcess(os.Getpid())
	p.Signal(syscall.SIGTERM)

	// Wait for Serve to return
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Serve returned error: %s", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for Serve to shut down")
	}
}

func TestCreateUserWritesToStderr(t *testing.T) {
	// Capture stderr by redirecting
	r, w, _ := os.Pipe()
	oldStderr := os.Stderr
	os.Stderr = w

	dbPath := filepath.Join(t.TempDir(), "test.db")
	dsn := "file:" + dbPath + "?cache=shared"

	err := CreateUser("logcheck@test.com", "pass", "admin", "logcheck@test.com", dsn)
	if err != nil {
		os.Stderr = oldStderr
		t.Fatal(err)
	}

	w.Close()
	os.Stderr = oldStderr

	var buf [512]byte
	n, _ := r.Read(buf[:])
	output := string(buf[:n])

	if output == "" {
		t.Fatal("expected output to stderr")
	}
	if !strings.Contains(output, "User created: logcheck@test.com") {
		t.Fatalf("expected user creation log, got %s", output)
	}
}
