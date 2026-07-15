package database

import (
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestCreateAndGetGallery(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	g, err := db.CreateGallery(&models.Gallery{
		SiteID: site.ID,
		Title:  "Test Gallery",
		Slug:   "test-gallery",
	})
	if err != nil {
		t.Fatal(err)
	}
	if g.ID == 0 {
		t.Fatal("gallery id is 0")
	}
	if g.Title != "Test Gallery" {
		t.Fatalf("expected Test Gallery, got %s", g.Title)
	}

	got, err := db.GetGallery(site.ID, g.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Slug != "test-gallery" {
		t.Fatalf("expected test-gallery, got %s", got.Slug)
	}
}

func TestListGalleries(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.CreateGallery(&models.Gallery{SiteID: site.ID, Title: "G1", Slug: "g1"})
	db.CreateGallery(&models.Gallery{SiteID: site.ID, Title: "G2", Slug: "g2"})

	galleries, err := db.ListGalleries(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(galleries) != 2 {
		t.Fatalf("expected 2 galleries, got %d", len(galleries))
	}
}

func TestUpdateGallery(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	g, _ := db.CreateGallery(&models.Gallery{SiteID: site.ID, Title: "Original", Slug: "orig"})
	g.Title = "Updated"
	if err := db.UpdateGallery(site.ID, g); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetGallery(site.ID, g.ID)
	if got.Title != "Updated" {
		t.Fatalf("expected Updated, got %s", got.Title)
	}
}

func TestDeleteGallery(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	g, _ := db.CreateGallery(&models.Gallery{SiteID: site.ID, Title: "To Delete", Slug: "to-delete"})
	if err := db.DeleteGallery(site.ID, g.ID); err != nil {
		t.Fatal(err)
	}

	_, err := db.GetGallery(site.ID, g.ID)
	if err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestGalleryAddAndListMedia(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	g, _ := db.CreateGallery(&models.Gallery{SiteID: site.ID, Title: "G", Slug: "g"})
	med, _ := db.CreateMedia(&models.Media{
		SiteID: site.ID, Filename: "photo.jpg", MimeType: "image/jpeg",
		SizeBytes: 100, UploadedBy: u.ID,
	})

	gm, err := db.AddGalleryMedia(&models.GalleryMedia{
		GalleryID: g.ID,
		MediaID:   med.ID,
		SortOrder: 1,
		Caption:   "A photo",
	})
	if err != nil {
		t.Fatal(err)
	}
	if gm.ID == 0 {
		t.Fatal("gallery media id is 0")
	}

	items, err := db.ListGalleryMedia(g.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 media item, got %d", len(items))
	}
	if items[0].Caption != "A photo" {
		t.Fatalf("expected 'A photo', got %s", items[0].Caption)
	}
	if items[0].Filename != "photo.jpg" {
		t.Fatalf("expected photo.jpg, got %s", items[0].Filename)
	}
}

func TestRemoveGalleryMedia(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	g, _ := db.CreateGallery(&models.Gallery{SiteID: site.ID, Title: "G", Slug: "g"})
	med, _ := db.CreateMedia(&models.Media{
		SiteID: site.ID, Filename: "p.jpg", MimeType: "image/jpeg",
		SizeBytes: 100, UploadedBy: u.ID,
	})
	gm, _ := db.AddGalleryMedia(&models.GalleryMedia{GalleryID: g.ID, MediaID: med.ID, SortOrder: 1})

	if err := db.RemoveGalleryMedia(site.ID, gm.ID); err != nil {
		t.Fatal(err)
	}

	items, _ := db.ListGalleryMedia(g.ID, nil)
	if len(items) != 0 {
		t.Fatal("expected 0 items after remove")
	}
}

func TestListGalleryCategories(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	g, _ := db.CreateGallery(&models.Gallery{SiteID: site.ID, Title: "G", Slug: "g"})

	// Gallery categories use the gallery_categories table via database calls
	// directly since there's no CreateGalleryCategory function. We test the
	// query returns empty for a gallery with no categories.
	cats, err := db.ListGalleryCategories(g.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 0 {
		t.Fatalf("expected 0 categories, got %d", len(cats))
	}
}
