package database

import "testing"

func TestBuildQuerySQLite(t *testing.T) {
	q := BuildQuery("sqlite", "SELECT * FROM pages WHERE id = ?")
	if q != "SELECT * FROM pages WHERE id = ?" {
		t.Fatalf("sqlite should keep ? placeholders, got: %s", q)
	}
}

func TestBuildQueryPostgres(t *testing.T) {
	q := BuildQuery("pgx", "SELECT * FROM pages WHERE id = ? AND site_id = ?")
	expected := "SELECT * FROM pages WHERE id = $1 AND site_id = $2"
	if q != expected {
		t.Fatalf("expected %q, got %q", expected, q)
	}
}

func TestBuildQueryPostgresNoPlaceholders(t *testing.T) {
	q := BuildQuery("pgx", "SELECT * FROM pages")
	if q != "SELECT * FROM pages" {
		t.Fatalf("unmodified query expected, got: %s", q)
	}
}

func TestBuildQueryPostgresMultiple(t *testing.T) {
	q := BuildQuery("pgx", "INSERT INTO pages (title, slug, content) VALUES (?, ?, ?)")
	expected := "INSERT INTO pages (title, slug, content) VALUES ($1, $2, $3)"
	if q != expected {
		t.Fatalf("expected %q, got %q", expected, q)
	}
}
