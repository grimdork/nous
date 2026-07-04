package publisher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/grimdork/nous/internal/database"
)

func TestPublishCSS(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}

	user, _ := db.CreateUser("admin@test.com", "hash", "Admin", "admin")
	site, _ := db.CreateSite("Test", "example.com", user.ID)
	p := newTestPublisher(t, db)

	os.MkdirAll(filepath.Join(p.dir, "sites", "1", "public"), 0755)
	if err := p.publishCSS(site.ID); err != nil {
		t.Fatal(err)
	}

	outPath := filepath.Join(p.dir, "sites", "1", "public", "main.css")
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "margin") {
		t.Fatalf("expected CSS content, got %s", string(data))
	}
}

func TestPublishThemeNoOverrides(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}

	user, _ := db.CreateUser("admin@test.com", "hash", "Admin", "admin")
	site, _ := db.CreateSite("Test", "example.com", user.ID)
	p := newTestPublisher(t, db)

	if err := p.publishTheme(site.ID); err != nil {
		t.Fatal(err)
	}

	outPath := filepath.Join(p.dir, "sites", "1", "public", "theme.css")
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatal("expected theme.css to not exist when no overrides")
	}
}

func TestPublishThemeWithOverrides(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}

	user, _ := db.CreateUser("admin@test.com", "hash", "Admin", "admin")
	site, _ := db.CreateSite("Test", "example.com", user.ID)
	db.SetSetting(site.ID, "theme_color_primary", "#ff0000")
	p := newTestPublisher(t, db)

	os.MkdirAll(filepath.Join(p.dir, "sites", "1", "public"), 0755)
	if err := p.publishTheme(site.ID); err != nil {
		t.Fatal(err)
	}

	outPath := filepath.Join(p.dir, "sites", "1", "public", "theme.css")
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "#ff0000") {
		t.Fatalf("expected colour override in theme.css, got %s", string(data))
	}
}
