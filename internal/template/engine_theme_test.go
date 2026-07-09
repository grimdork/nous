package template

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/grimdork/nous/templates"
)

func TestIsStockTheme(t *testing.T) {
	e := New(templates.Core, "")
	if !e.IsStockTheme("core") {
		t.Fatal("expected 'core' to be a stock theme")
	}
	if !e.IsStockTheme("neon") {
		t.Fatal("expected 'neon' to be a stock theme")
	}
	if e.IsStockTheme("nonexistent") {
		t.Fatal("expected 'nonexistent' to not be a stock theme")
	}
	if e.IsStockTheme("") {
		t.Fatal("expected empty string to not be a stock theme")
	}
}

func TestListEmbeddedThemes(t *testing.T) {
	e := New(templates.Core, "")
	themes := e.ListEmbeddedThemes()
	if len(themes) == 0 {
		t.Fatal("expected at least one embedded theme")
	}
	found := false
	for _, name := range themes {
		if name == "core" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected 'core' in embedded themes, got %v", themes)
	}
	found = false
	for _, name := range themes {
		if name == "neon" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected 'neon' in embedded themes, got %v", themes)
	}
}

func TestListThemesNoDisk(t *testing.T) {
	e := New(templates.Core, "")
	themes := e.ListThemes()
	if len(themes) != 1 || themes[0] != "core" {
		t.Fatalf("expected only 'core' theme, got %v", themes)
	}
}

func TestListThemesWithDisk(t *testing.T) {
	dir := t.TempDir()
	themeDir := filepath.Join(dir, "themes", "custom")
	os.MkdirAll(themeDir, 0755)
	os.WriteFile(filepath.Join(themeDir, "theme.json"), []byte(`{"name":"custom"}`), 0644)

	e := New(templates.Core, dir)
	themes := e.ListThemes()
	found := false
	for _, th := range themes {
		if th == "custom" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected 'custom' in themes list, got %v", themes)
	}
}

func TestListThemesDiskWithoutJSON(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "themes", "incomplete"), 0755)

	e := New(templates.Core, dir)
	themes := e.ListThemes()
	for _, th := range themes {
		if th == "incomplete" {
			t.Fatal("expected incomplete theme to not appear without theme.json")
		}
	}
}

func TestCopyEmbeddedTheme(t *testing.T) {
	dir := t.TempDir()
	e := New(templates.Core, "")

	dst := filepath.Join(dir, "copied-theme")
	err := e.CopyEmbeddedTheme("core", dst)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dst, "theme.json")); os.IsNotExist(err) {
		t.Fatal("expected theme.json to be copied")
	}
	if _, err := os.Stat(filepath.Join(dst, "page", "body.gohtml")); os.IsNotExist(err) {
		t.Fatal("expected page/body.gohtml to be copied")
	}
}

func TestCopyEmbeddedThemeNonexistent(t *testing.T) {
	dir := t.TempDir()
	e := New(templates.Core, "")

	err := e.CopyEmbeddedTheme("nonexistent", filepath.Join(dir, "out"))
	if err == nil {
		t.Fatal("expected error for nonexistent theme")
	}
}

func TestReadFileDiskBeforeEmbed(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "themes", "core"), 0755)
	os.WriteFile(filepath.Join(dir, "themes", "core", "theme.json"), []byte(`{"name":"overridden"}`), 0644)

	e := New(templates.Core, dir)
	content, err := e.ReadFile("themes/core/theme.json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content, "overridden") {
		t.Fatalf("expected disk version to override embedded, got %s", content)
	}
}
