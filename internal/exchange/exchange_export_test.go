package exchange

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestExportSite(t *testing.T) {
	db := newTestDB(t)
	siteID, _ := createTestData(t, db)

	exp, err := ExportSite(db, siteID)
	if err != nil {
		t.Fatal(err)
	}
	if exp.Site.Name != "Test Site" {
		t.Fatalf("expected Test Site, got %s", exp.Site.Name)
	}
	if len(exp.Pages) != 1 {
		t.Fatalf("expected 1 page, got %d", len(exp.Pages))
	}
	if len(exp.Categories) != 1 {
		t.Fatalf("expected 1 category, got %d", len(exp.Categories))
	}
	if len(exp.Tags) != 1 {
		t.Fatalf("expected 1 tag, got %d", len(exp.Tags))
	}
	if len(exp.Navbars) != 1 {
		t.Fatalf("expected 1 navbar, got %d", len(exp.Navbars))
	}
	if len(exp.Sidebars) != 1 {
		t.Fatalf("expected 1 sidebar, got %d", len(exp.Sidebars))
	}
	if len(exp.Settings) == 0 {
		t.Fatal("expected settings to be non-empty")
	}
}

func TestExportImportRoundTrip(t *testing.T) {
	db := newTestDB(t)
	siteID, userID := createTestData(t, db)

	exp, err := ExportSite(db, siteID)
	if err != nil {
		t.Fatal(err)
	}

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "export.json")
	data, err := json.Marshal(exp)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	db2 := newTestDB(t)
	if err := ImportJSON(db2, 0, path, userID); err != nil {
		t.Fatalf("import error: %s", err)
	}

	imp := db2.ListSites
	sites, _ := imp()
	if len(sites) == 0 {
		t.Fatal("expected at least one site after import")
	}

	pages, _ := db2.ListPages(sites[0].ID, "", "", 0, 50)
	if len(pages) != 1 {
		t.Fatalf("expected 1 page after import, got %d", len(pages))
	}
	if pages[0].Title != "Hello" {
		t.Fatalf("expected Hello, got %s", pages[0].Title)
	}

	cats, _ := db2.ListCategories(sites[0].ID)
	if len(cats) != 1 {
		t.Fatalf("expected 1 category after import, got %d", len(cats))
	}

	tags, _ := db2.ListTags(sites[0].ID)
	if len(tags) != 1 {
		t.Fatalf("expected 1 tag after import, got %d", len(tags))
	}

	settings, _ := db2.GetAllSettings(sites[0].ID)
	if settings["site_name"] != "Test Site" {
		t.Fatalf("expected site_name=Test Site, got %s", settings["site_name"])
	}
}

func TestExportToFile(t *testing.T) {
	db := newTestDB(t)
	siteID, _ := createTestData(t, db)

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "export.json")

	if err := ExportToFile(db, siteID, path); err != nil {
		t.Fatalf("ExportToFile error: %s", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var exp Export
	if err := json.Unmarshal(data, &exp); err != nil {
		t.Fatal(err)
	}
	if exp.Site.Name != "Test Site" {
		t.Fatalf("expected Test Site, got %s", exp.Site.Name)
	}
}

func TestExportJSONRoundTrip(t *testing.T) {
	db := newTestDB(t)
	siteID, _ := createTestData(t, db)

	exp, err := ExportSite(db, siteID)
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(exp)
	if err != nil {
		t.Fatal(err)
	}

	var dec Export
	if err := json.Unmarshal(data, &dec); err != nil {
		t.Fatal(err)
	}

	if dec.Site.Name != "Test Site" {
		t.Fatalf("expected Test Site, got %s", dec.Site.Name)
	}
	if len(dec.Pages) != 1 {
		t.Fatalf("expected 1 page, got %d", len(dec.Pages))
	}
}
