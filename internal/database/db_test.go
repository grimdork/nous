package database

import (
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func newTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("opening test db: %s", err)
	}
	t.Cleanup(func() { db.Close() })

	if err := db.RunMigrations(); err != nil {
		t.Fatalf("running migrations: %s", err)
	}
	return db
}

func createTestUser(t *testing.T, db *DB) *models.User {
	t.Helper()
	u, err := db.CreateUser("admin@test.com", "$2a$10$hash", "Admin", "admin")
	if err != nil {
		t.Fatalf("creating test user: %s", err)
	}
	return u
}

func createTestSite(t *testing.T, db *DB, ownerID int64) *models.Site {
	t.Helper()
	site, err := db.CreateSite("Test Site", "example.com", ownerID)
	if err != nil {
		t.Fatalf("creating test site: %s", err)
	}
	return site
}

func TestOpenMemory(t *testing.T) {
	db := newTestDB(t)
	if db == nil {
		t.Fatal("db is nil")
	}
	if db.Driver != "sqlite" {
		t.Fatalf("expected sqlite driver, got %s", db.Driver)
	}
}
