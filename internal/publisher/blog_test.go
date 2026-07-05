package publisher

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

func TestPublishBlogFrontWithHomePage(t *testing.T) {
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
		SiteID: site.ID, AuthorID: user.ID, Title: "Home", Slug: "home",
		Type: "page", Status: "published", Content: "Welcome", IsHome: true,
	})
	db.CreatePage(&models.Page{
		SiteID: site.ID, AuthorID: user.ID, Title: "Blog", Slug: "blog",
		Type: "blog", Status: "published", Content: "",
		SidebarMode: "blog", PostsPerPage: 2, BlogStyle: "index",
	})
	db.CreatePage(&models.Page{
		SiteID: site.ID, AuthorID: user.ID, Title: "Post 1", Slug: "post-1",
		Type: "post", Status: "published", Content: "Content 1",
	})
	db.CreatePage(&models.Page{
		SiteID: site.ID, AuthorID: user.ID, Title: "Post 2", Slug: "post-2",
		Type: "post", Status: "published", Content: "Content 2",
	})

	allPages, _ := db.ListPages(site.ID, "", "published", 0, 1000)
	if err := p.PublishSite(site.ID); err != nil {
		t.Fatal(err)
	}
	_ = allPages

	outPath := filepath.Join(p.dir, "sites", "1", "public", "blog", "index.html")
	if _, err := os.Stat(outPath); os.IsNotExist(err) {
		t.Fatal("expected blog front at /blog/ when home page exists")
	}
}

func TestPublishBlogFront(t *testing.T) {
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
		SiteID: site.ID, AuthorID: user.ID, Title: "Post 1", Slug: "post-1",
		Type: "post", Status: "published", Content: "Post 1 content",
	})
	db.CreatePage(&models.Page{
		SiteID: site.ID, AuthorID: user.ID, Title: "Post 2", Slug: "post-2",
		Type: "post", Status: "published", Content: "Post 2 content",
	})
	db.CreatePage(&models.Page{
		SiteID: site.ID, AuthorID: user.ID, Title: "Blog", Slug: "blog",
		Type: "blog", Status: "published", Content: "",
	})

	allPages, _ := db.ListPages(site.ID, "", "published", 0, 1000)
	if len(allPages) == 0 {
		t.Fatal("expected pages to exist")
	}

	if err := p.publishBlogFront(site.ID, allPages); err != nil {
		t.Fatal(err)
	}

	outPath := filepath.Join(p.dir, "sites", "1", "public", "blog", "index.html")
	// blog front may be at root if no home page set
	if _, err := os.Stat(outPath); err != nil {
		outPath = filepath.Join(p.dir, "sites", "1", "public", "index.html")
		if _, err := os.Stat(outPath); err != nil {
			t.Fatal("expected blog front to exist")
		}
	}
}

func TestGroupPostsByMonth(t *testing.T) {
	now := models.TimestampNow()
	ts := now

	posts := []models.Page{
		{Title: "Post 1", PublishedAt: &ts},
		{Title: "Post 2", PublishedAt: &ts},
	}
	years := groupPostsByMonth(posts)
	if len(years) == 0 {
		t.Fatal("expected at least 1 year")
	}
	if len(years[0].Months) == 0 {
		t.Fatal("expected at least 1 month")
	}
	if len(years[0].Months[0].Posts) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(years[0].Months[0].Posts))
	}
}

func TestGroupPostsByMonthSkipsZeroTime(t *testing.T) {
	posts := []models.Page{
		{Title: "No Date", PublishedAt: nil},
	}
	years := groupPostsByMonth(posts)
	if len(years) != 0 {
		t.Fatal("expected 0 years for unset timestamps")
	}
}

func TestBlogWidgetsDisabled(t *testing.T) {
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

	db.SetSetting(site.ID, "blog_show_recent", "false")
	db.SetSetting(site.ID, "blog_show_categories", "false")
	db.SetSetting(site.ID, "blog_show_archive", "false")

	widgets := p.loadBlogWidgets(site.ID)
	if _, ok := widgets["RecentPosts"]; ok {
		t.Fatal("expected RecentPosts to be hidden")
	}
	if _, ok := widgets["WidgetCategories"]; ok {
		t.Fatal("expected WidgetCategories to be hidden")
	}
	if _, ok := widgets["ArchiveMonths"]; ok {
		t.Fatal("expected ArchiveMonths to be hidden")
	}
}

func TestBlogWidgets(t *testing.T) {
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
		SiteID: site.ID, AuthorID: user.ID, Title: "Post", Slug: "post",
		Type: "post", Status: "published", Content: "Content",
	})
	db.SetSetting(site.ID, "blog_recent_count", "3")

	widgets := p.loadBlogWidgets(site.ID)
	if _, ok := widgets["RecentPosts"]; !ok {
		t.Fatal("expected RecentPosts in blog widgets")
	}
	if _, ok := widgets["AllCategories"]; !ok {
		t.Fatal("expected AllCategories in blog widgets")
	}
}
