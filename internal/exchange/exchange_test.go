package exchange

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

func newTestDB(t *testing.T) *database.DB {
	t.Helper()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatalf("opening test db: %s", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.RunMigrations(); err != nil {
		t.Fatalf("running migrations: %s", err)
	}
	return db
}

func createTestData(t *testing.T, db *database.DB) (int64, int64) {
	t.Helper()
	u, _ := db.CreateUser("admin@test.com", "hash", "Admin", "admin")
	site, _ := db.CreateSite("Test Site", "example.com", u.ID)

	cat, _ := db.CreateCategory("Tech", "tech", "Tech category", site.ID, nil, 0)
	tag, _ := db.CreateTag("Golang", "golang", site.ID)

	page, _ := db.CreatePage(&models.Page{
		SiteID:   site.ID,
		Type:     "blog",
		Title:    "Hello",
		Slug:     "hello",
		Content:  "<p>World</p>",
		Status:   "published",
		AuthorID: u.ID,
		Template: "default",
	})
	db.SetPageCategories(page.ID, []int64{cat.ID})
	db.SetPageTags(page.ID, []int64{tag.ID})

	db.SetSetting(site.ID, "site_name", "Test Site")
	db.CreateNavbar("Main", site.ID, "")
	db.CreateSidebar("Right", "<p>Widget</p>", "html", site.ID, 0)

	return site.ID, u.ID
}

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
	if err := ImportJSON(db2, path, userID); err != nil {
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

func TestWXRParse(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.xml")
	wxr := `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:wp="http://wordpress.org/export/1.2/" xmlns:content="http://purl.org/rss/1.0/modules/content/">
<channel>
<title>Test Blog</title>
<wp:category><wp:term_id>1</wp:term_id><wp:category_nicename>tech</wp:category_nicename><wp:cat_name>Technology</wp:cat_name></wp:category>
<wp:tag><wp:term_id>1</wp:term_id><wp:tag_slug>golang</wp:tag_slug><wp:tag_name>Golang</wp:tag_name></wp:tag>
<item>
<title>Hello World</title>
<wp:post_type>post</wp:post_type>
<wp:status>publish</wp:status>
<content:encoded><![CDATA[<p>Hello</p>]]></content:encoded>
<category domain="category" nicename="tech">Technology</category>
</item>
</channel>
</rss>`
	if err := os.WriteFile(path, []byte(wxr), 0644); err != nil {
		t.Fatal(err)
	}

	db := newTestDB(t)
	u, _ := db.CreateUser("admin@test.com", "hash", "Admin", "admin")

	if err := ImportWXR(db, path, u.ID); err != nil {
		t.Fatalf("importing WXR: %s", err)
	}

	pages, _ := db.ListPages(1, "", "", 0, 50)
	if len(pages) != 1 {
		t.Fatalf("expected 1 page, got %d", len(pages))
	}
	if pages[0].Title != "Hello World" {
		t.Fatalf("expected 'Hello World', got %s", pages[0].Title)
	}

	cats, _ := db.ListCategories(1)
	if len(cats) != 1 {
		t.Fatalf("expected 1 category, got %d", len(cats))
	}
	if cats[0].Name != "Technology" {
		t.Fatalf("expected Technology, got %s", cats[0].Name)
	}

	tags, _ := db.ListTags(1)
	if len(tags) != 1 {
		t.Fatalf("expected 1 tag, got %d", len(tags))
	}
	if tags[0].Name != "Golang" {
		t.Fatalf("expected Golang, got %s", tags[0].Name)
	}
}
