package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/grimdork/nous/internal/database"
)

func TestCreateUser(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	dsn := "file:" + dbPath + "?cache=shared"

	err := CreateUser("test@example.com", "password123", "admin", dsn)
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

	err := CreateUser("editor@test.com", "pass", "editor", dsn)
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

	err := CreateUser("siteowner@test.com", "pass", "admin", dsn)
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
	err := CreateUser("fail@test.com", "pass", "admin", "")
	if err == nil {
		t.Fatal("expected error with empty DSN")
	}
}

func TestCreateUserDuplicateEmail(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	dsn := "file:" + dbPath + "?cache=shared"

	err := CreateUser("dup@test.com", "pass", "admin", dsn)
	if err != nil {
		t.Fatal(err)
	}

	err = CreateUser("dup@test.com", "other", "editor", dsn)
	if err == nil {
		t.Fatal("expected error for duplicate email")
	}
}

func TestCreateUserWritesToStderr(t *testing.T) {
	// Capture stderr by redirecting
	r, w, _ := os.Pipe()
	oldStderr := os.Stderr
	os.Stderr = w

	dbPath := filepath.Join(t.TempDir(), "test.db")
	dsn := "file:" + dbPath + "?cache=shared"

	err := CreateUser("logcheck@test.com", "pass", "admin", dsn)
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
