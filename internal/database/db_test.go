package database

import (
	"context"
	"database/sql"
	"fmt"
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

func TestWithTxCommit(t *testing.T) {
	db := newTestDB(t)

	err := db.WithTx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec("SELECT 1")
		return err
	})
	if err != nil {
		t.Fatalf("commit: %s", err)
	}
}

func TestWithTxRollback(t *testing.T) {
	db := newTestDB(t)

	// Create a user inside a transaction, then roll back
	u := createTestUser(t, db)
	userID := u.ID

	err := db.WithTx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE users SET display_name = ? WHERE id = ?", "Rolled Back", userID)
		if err != nil {
			return err
		}
		return fmt.Errorf("force rollback")
	})
	if err == nil {
		t.Fatal("expected error")
	}

	// Verify the update was rolled back
	user, err := db.GetUserByID(userID)
	if err != nil {
		t.Fatal(err)
	}
	if user.DisplayName == "Rolled Back" {
		t.Fatal("expected rollback to revert the update")
	}
}

func TestPrepareQ(t *testing.T) {
	db := newTestDB(t)
	stmt, err := db.PrepareQ("SELECT COUNT(*) FROM sites WHERE id = ?")
	if err != nil {
		t.Fatalf("preparing query: %s", err)
	}
	defer stmt.Close()

	var count int
	if err := stmt.QueryRow(1).Scan(&count); err != nil {
		t.Fatalf("executing prepared query: %s", err)
	}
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

func TestDetectDriver(t *testing.T) {
	tests := []struct {
		name       string
		dsn        string
		wantDriver string
		wantDSN    string
	}{
		{"postgres", "postgres://user:pass@localhost/db", "pgx", "postgres://user:pass@localhost/db"},
		{"postgresql", "postgresql://host/db", "pgx", "postgresql://host/db"},
		{"sqlite memory", ":memory:", "sqlite", ":memory:"},
		{"sqlite file", "/path/to/db.sqlite", "sqlite", "/path/to/db.sqlite"},
		{"sqlite file prefix", "file:/path/to/db.sqlite", "sqlite", "file:/path/to/db.sqlite"},
		{"sqlite with params", "/path/to/db.sqlite?_pragma=1", "sqlite", "/path/to/db.sqlite?_pragma=1"},
		{"sqlite uri prefix", "sqlite:///path/to/db.sqlite", "sqlite", "/path/to/db.sqlite"},
		{"empty", "", "sqlite", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			driver, dsn := detectDriver(tt.dsn)
			if driver != tt.wantDriver {
				t.Errorf("detectDriver(%q) driver = %q, want %q", tt.dsn, driver, tt.wantDriver)
			}
			if dsn != tt.wantDSN {
				t.Errorf("detectDriver(%q) dsn = %q, want %q", tt.dsn, dsn, tt.wantDSN)
			}
		})
	}
}

func TestMigrationIdempotency(t *testing.T) {
	db := newTestDB(t)
	// RunMigrations already ran in newTestDB, running again should be a no-op
	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}
}

func TestMigrationAlreadyApplied(t *testing.T) {
	db := newTestDB(t)
	// Run a custom migration
	err := db.runMigration(999, "SELECT 1;", "SELECT 1;")
	if err != nil {
		t.Fatalf("first run: %s", err)
	}
	// Running again should hit count > 0 and return nil
	err = db.runMigration(999, "SELECT 1;", "SELECT 1;")
	if err != nil {
		t.Fatalf("second run: %s", err)
	}
}

func TestMigrationSQLForgiveness(t *testing.T) {
	db := newTestDB(t)
	sql := "ALTER TABLE sites ADD COLUMN test_col TEXT;"
	err := db.runMigration(998, sql, sql)
	if err != nil {
		t.Fatalf("first run: %s", err)
	}
	// Delete the record so it runs again and hits duplicate column
	_, err = db.ExecQ("DELETE FROM schema_migrations WHERE version = ?", 998)
	if err != nil {
		t.Fatal(err)
	}
	err = db.runMigration(998, sql, sql)
	if err != nil {
		t.Fatalf("forgiveness test: %s", err)
	}
}

func TestMigrationInvalidSQL(t *testing.T) {
	db := newTestDB(t)
	err := db.runMigration(997, "INVALID SQL;", "INVALID SQL;")
	if err == nil {
		t.Fatal("expected error for invalid SQL")
	}
}

func TestMigrationRecordingError(t *testing.T) {
	db := newTestDB(t)
	sql := "SELECT 1;"

	// First run should succeed and record the migration
	err := db.runMigration(996, sql, sql)
	if err != nil {
		t.Fatalf("first run: %s", err)
	}

	// Delete the migration record so next run tries to execute again
	_, err = db.ExecQ("DELETE FROM schema_migrations WHERE version = ?", 996)
	if err != nil {
		t.Fatal(err)
	}

	// Now make recording fail by dropping the schema_migrations table
	_, err = db.Exec("DROP TABLE schema_migrations")
	if err != nil {
		t.Fatal(err)
	}

	// Run migration again — SQL execution succeeds but recording fails
	err = db.runMigration(996, sql, sql)
	if err == nil {
		t.Fatal("expected error for recording failure")
	}
}

func TestRawSQLitePath(t *testing.T) {
	tests := []struct {
		name string
		dsn  string
		want string
	}{
		{"simple", "/path/to/db.sqlite", "/path/to/db.sqlite"},
		{"file prefix", "file:/path/to/db.sqlite", "/path/to/db.sqlite"},
		{"with query params", "/path/to/db.sqlite?_pragma=journal_mode", "/path/to/db.sqlite"},
		{"memory", ":memory:", ":memory:"},
		{"empty", "", ""},
		{"only query", "?mode=memory", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rawSQLitePath(tt.dsn)
			if got != tt.want {
				t.Errorf("rawSQLitePath(%q) = %q, want %q", tt.dsn, got, tt.want)
			}
		})
	}
}
