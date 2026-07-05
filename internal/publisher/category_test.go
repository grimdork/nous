package publisher

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

func TestPublishCategoryPagesEmpty(t *testing.T) {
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

	if err := p.publishCategoryPages(site.ID); err != nil {
		t.Fatal(err)
	}
}

func TestPublishCategoryPages(t *testing.T) {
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

	cat, _ := db.CreateCategory("News", "news", "", site.ID, nil, 0)
	articlePage, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, AuthorID: user.ID, Title: "Article", Slug: "article",
		Type: "post", Status: "published", Content: "News article",
	})
	db.SetPageCategories(articlePage.ID, []int64{cat.ID})

	if err := p.publishCategoryPages(site.ID); err != nil {
		t.Fatal(err)
	}

	outPath := filepath.Join(p.dir, "sites", "1", "public", "category", "news", "index.html")
	if _, err := os.Stat(outPath); os.IsNotExist(err) {
		t.Fatal("expected category page to exist")
	}
}

func TestLoadCategoryNavDisabled(t *testing.T) {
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
	db.SetSetting(site.ID, "show_category_nav", "false")
	p := newTestPublisher(t, db)

	nav := p.loadCategoryNav(site.ID)
	if nav["ShowCategoryNav"] != false {
		t.Fatal("expected ShowCategoryNav to be false")
	}
}

func TestLoadCategoryNavThreeColumns(t *testing.T) {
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
	db.SetSetting(site.ID, "category_columns", "3")
	p := newTestPublisher(t, db)

	nav := p.loadCategoryNav(site.ID)
	if nav["CategoryColumns"] != "3" {
		t.Fatalf("expected CategoryColumns '3', got %v", nav["CategoryColumns"])
	}
}

func TestLoadCategoryNav(t *testing.T) {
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

	db.CreateCategory("News", "news", "", site.ID, nil, 0)

	nav := p.loadCategoryNav(site.ID)
	if nav["ShowCategoryNav"] != true {
		t.Fatal("expected ShowCategoryNav to be true")
	}
	if nav["CategoryColumns"] != "2" {
		t.Fatalf("expected CategoryColumns '2', got %v", nav["CategoryColumns"])
	}
}
