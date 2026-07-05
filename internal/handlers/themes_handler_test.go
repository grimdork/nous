package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestListThemes(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/themes", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Themes []struct {
			Name    string `json:"name"`
			IsStock bool   `json:"is_stock"`
		} `json:"themes"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Themes) < 1 {
		t.Fatal("expected at least 1 theme")
	}
}

func TestCreateAndGetTheme(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"name":"test-theme"}`
	w := f.request(t, "POST", "/_admin/api/themes", body, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// Get by name
	w = f.request(t, "GET", "/_admin/api/themes/test-theme", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateThemeInvalidName(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"name":"invalid name with spaces"}`
	w := f.request(t, "POST", "/_admin/api/themes", body, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateExistingTheme(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"name":"core"}`
	w := f.request(t, "POST", "/_admin/api/themes", body, token)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpdateTheme(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	f.request(t, "POST", "/_admin/api/themes", `{"name":"updatable"}`, token)

	body := `{"title":"Updated Title","description":"New description"}`
	w := f.request(t, "PUT", "/_admin/api/themes/updatable", body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpdateThemeWithPageTypes(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	f.request(t, "POST", "/_admin/api/themes", `{"name":"typefilter"}`, token)

	// enabled_page_types triggers the page_types filtering logic
	body := `{"enabled_page_types":"page,gallery"}`
	w := f.request(t, "PUT", "/_admin/api/themes/typefilter", body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpdateThemeWithPageTypesNonexistent(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"enabled_page_types":"gallery"}`
	w := f.request(t, "PUT", "/_admin/api/themes/nonexistent", body, token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDeleteTheme(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	f.request(t, "POST", "/_admin/api/themes", `{"name":"deletable"}`, token)

	w := f.request(t, "DELETE", "/_admin/api/themes/deletable", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDeleteNonexistentTheme(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "DELETE", "/_admin/api/themes/nonexistent", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetNonexistentTheme(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/themes/nonexistent", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCoreThemeCannotBeDeleted(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "DELETE", "/_admin/api/themes/core", "", token)
	if w.Code == http.StatusOK {
		t.Fatal("core theme should not be deletable")
	}
}

func TestCoreThemeCannotBeUpdated(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "PUT", "/_admin/api/themes/core", `{"title":"Hacked"}`, token)
	if w.Code == http.StatusOK {
		t.Fatal("core theme should not be updatable")
	}
}

func TestThemeExport(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create a theme first (this creates the directory)
	f.request(t, "POST", "/_admin/api/themes", `{"name":"exportable"}`, token)

	w := f.request(t, "GET", "/_admin/api/themes/export?name=exportable", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "zip") {
		t.Fatalf("expected zip content type, got %s", ct)
	}
}

func TestThemeExportNonexistent(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/themes/export?name=nonexistent", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestListThemesSkipsMalformedJSON(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create an on-disk theme directory with malformed theme.json
	themeDir := filepath.Join(f.cfg.DataDir, "themes", "broken-theme")
	if err := os.MkdirAll(themeDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(themeDir, "theme.json"), []byte("{invalid json}"), 0644); err != nil {
		t.Fatal(err)
	}

	w := f.request(t, "GET", "/_admin/api/themes", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	// Should not include the broken theme
	if strings.Contains(w.Body.String(), "broken-theme") {
		t.Fatal("broken theme should be excluded from listing")
	}
}

func TestDeleteThemeInUse(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create a theme first
	f.request(t, "POST", "/_admin/api/themes", `{"name":"inuse-theme"}`, token)

	// Set the site to use this theme via DB
	if err := f.db.UpdateSite(f.siteID, "Test Site", "test.example.com", "inuse-theme"); err != nil {
		t.Fatal(err)
	}

	w := f.request(t, "DELETE", "/_admin/api/themes/inuse-theme", "", token)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", w.Code, w.Body.String())
	}
}

func TestListThemesConcurrent(t *testing.T) {
	f := newTestFixture(t)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/_admin/api/themes", nil)
			f.handler.listThemes(w, r)
			if w.Code != http.StatusOK {
				t.Errorf("expected 200, got %d", w.Code)
			}
		}()
	}
	wg.Wait()
}

func TestListThemesWithMissingThemeJSON(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create a theme directory with no theme.json at all
	themeDir := filepath.Join(f.cfg.DataDir, "themes", "missing-json")
	if err := os.MkdirAll(themeDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Write some other file but no theme.json
	if err := os.WriteFile(filepath.Join(themeDir, "main.css"), []byte("body{}"), 0644); err != nil {
		t.Fatal(err)
	}

	w := f.request(t, "GET", "/_admin/api/themes", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	// Should not include the theme without theme.json
	if strings.Contains(w.Body.String(), "missing-json") {
		t.Fatal("theme without theme.json should be excluded from listing")
	}
}

func TestThemesAuthRequired(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/_admin/api/themes", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}
