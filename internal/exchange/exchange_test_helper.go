package exchange

import (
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
