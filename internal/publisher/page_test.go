package publisher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

func TestPublishPage(t *testing.T) {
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

	page, err := db.CreatePage(&models.Page{
		SiteID:   site.ID,
		AuthorID: user.ID,
		Title:    "Test Page",
		Slug:     "test-page",
		Type:     "page",
		Status:   "published",
		Content:  "<p>Hello</p>",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := p.PublishPage(page); err != nil {
		t.Fatal(err)
	}

	outPath := filepath.Join(p.dir, "sites", "1", "public", "test-page", "index.html")
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Hello") {
		t.Fatalf("expected page content, got %s", string(data))
	}
}

func TestPublishHomePage(t *testing.T) {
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

	page, err := db.CreatePage(&models.Page{
		SiteID:   site.ID,
		AuthorID: user.ID,
		Title:    "Home",
		Slug:     "home",
		Type:     "page",
		Status:   "published",
		Content:  "Welcome",
		IsHome:   true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := p.PublishPage(page); err != nil {
		t.Fatal(err)
	}

	outPath := filepath.Join(p.dir, "sites", "1", "public", "index.html")
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Welcome") {
		t.Fatalf("expected home page content, got %s", string(data))
	}
}

func TestRemovePage(t *testing.T) {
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

	page, _ := db.CreatePage(&models.Page{
		SiteID:   site.ID,
		AuthorID: user.ID,
		Title:    "Test",
		Slug:     "test-page",
		Type:     "page",
		Status:   "published",
		Content:  "Content",
	})
	p.PublishPage(page)

	if err := p.RemovePage(page); err != nil {
		t.Fatal(err)
	}

	outPath := filepath.Join(p.dir, "sites", "1", "public", "test-page", "index.html")
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatal("expected page file to be removed")
	}
}

func TestRemovePageNonexistent(t *testing.T) {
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

	page, _ := db.CreatePage(&models.Page{
		SiteID:   site.ID,
		AuthorID: user.ID,
		Title:    "Test",
		Slug:     "test",
		Type:     "page",
		Status:   "published",
		Content:  "Content",
	})

	err = p.RemovePage(page)
	if err != nil {
		t.Fatal("removing nonexistent page should not error")
	}
}

func TestPublishSiteIntegration(t *testing.T) {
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

	db.CreatePage(&models.Page{
		SiteID: site.ID, AuthorID: user.ID, Title: "About", Slug: "about",
		Type: "page", Status: "published", Content: "About us",
	})
	db.CreatePage(&models.Page{
		SiteID: site.ID, AuthorID: user.ID, Title: "Post 1", Slug: "post-1",
		Type: "post", Status: "published", Content: "A post",
	})
	db.CreatePage(&models.Page{
		SiteID: site.ID, AuthorID: user.ID, Title: "Draft", Slug: "draft",
		Type: "page", Status: "draft", Content: "Draft content",
	})

	if err := p.PublishSite(site.ID); err != nil {
		t.Fatal(err)
	}

	pagePath := filepath.Join(p.dir, "sites", "1", "public", "about", "index.html")
	if _, err := os.Stat(pagePath); os.IsNotExist(err) {
		t.Fatal("expected published page to exist")
	}

	draftPath := filepath.Join(p.dir, "sites", "1", "public", "draft", "index.html")
	if _, err := os.Stat(draftPath); !os.IsNotExist(err) {
		t.Fatal("expected draft page to not exist")
	}

	cssPath := filepath.Join(p.dir, "sites", "1", "public", "main.css")
	if _, err := os.Stat(cssPath); os.IsNotExist(err) {
		t.Fatal("expected CSS to exist")
	}
}
