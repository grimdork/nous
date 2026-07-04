package database

import (
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestSetPageMedia(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "page", Title: "P", Slug: "p",
		Status: "draft", AuthorID: u.ID, Template: "default",
	})
	m1, _ := db.CreateMedia(&models.Media{
		SiteID: site.ID, Filename: "a.jpg", MimeType: "image/jpeg",
		SizeBytes: 100, UploadedBy: u.ID,
	})
	m2, _ := db.CreateMedia(&models.Media{
		SiteID: site.ID, Filename: "b.jpg", MimeType: "image/jpeg",
		SizeBytes: 200, UploadedBy: u.ID,
	})

	if err := db.SetPageMedia(page.ID, []int64{m1.ID, m2.ID}); err != nil {
		t.Fatal(err)
	}

	items, err := db.GetPageMedia(page.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 media items, got %d", len(items))
	}
	if items[0].Filename != "a.jpg" {
		t.Fatalf("expected a.jpg, got %s", items[0].Filename)
	}
}

func TestSetPageMediaReplace(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "page", Title: "P", Slug: "p",
		Status: "draft", AuthorID: u.ID, Template: "default",
	})
	m, _ := db.CreateMedia(&models.Media{
		SiteID: site.ID, Filename: "a.jpg", MimeType: "image/jpeg",
		SizeBytes: 100, UploadedBy: u.ID,
	})

	db.SetPageMedia(page.ID, []int64{m.ID})

	// Replace with empty set
	if err := db.SetPageMedia(page.ID, []int64{}); err != nil {
		t.Fatal(err)
	}

	items, _ := db.GetPageMedia(page.ID)
	if len(items) != 0 {
		t.Fatalf("expected 0 items after replace, got %d", len(items))
	}
}
