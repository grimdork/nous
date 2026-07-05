package database

import (
	"context"
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestCreateAndGetMedia(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	media, err := db.CreateMedia(&models.Media{
		SiteID:     site.ID,
		Filename:   "test.jpg",
		MimeType:   "image/jpeg",
		SizeBytes:  1024,
		Width:      800,
		Height:     600,
		UploadedBy: u.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if media.ID == 0 {
		t.Fatal("media id is 0")
	}

	got, err := db.GetMedia(media.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Filename != "test.jpg" {
		t.Fatalf("expected test.jpg, got %s", got.Filename)
	}
}

func TestListMedia(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.CreateMedia(&models.Media{SiteID: site.ID, Filename: "a.jpg", MimeType: "image/jpeg", SizeBytes: 100, UploadedBy: u.ID})
	db.CreateMedia(&models.Media{SiteID: site.ID, Filename: "b.jpg", MimeType: "image/jpeg", SizeBytes: 200, UploadedBy: u.ID})

	items, err := db.ListMedia(site.ID, nil, 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 media items, got %d", len(items))
	}
}

func TestUpdateMedia(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	m, _ := db.CreateMedia(&models.Media{SiteID: site.ID, Filename: "old.jpg", MimeType: "image/jpeg", SizeBytes: 100, UploadedBy: u.ID})
	m.AltText = "Updated alt"
	if err := db.UpdateMedia(m); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetMedia(m.ID)
	if got.AltText != "Updated alt" {
		t.Fatalf("expected Updated alt, got %s", got.AltText)
	}
}

func TestDeleteMedia(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	m, _ := db.CreateMedia(&models.Media{SiteID: site.ID, Filename: "del.jpg", MimeType: "image/jpeg", SizeBytes: 100, UploadedBy: u.ID})
	if err := db.DeleteMedia(m.ID); err != nil {
		t.Fatal(err)
	}

	_, err := db.GetMedia(m.ID)
	if err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestListMediaByIDs(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	m1, _ := db.CreateMedia(&models.Media{SiteID: site.ID, Filename: "a.jpg", MimeType: "image/jpeg", SizeBytes: 100, UploadedBy: u.ID})
	m2, _ := db.CreateMedia(&models.Media{SiteID: site.ID, Filename: "b.jpg", MimeType: "image/jpeg", SizeBytes: 200, UploadedBy: u.ID})

	items, err := db.ListMediaByIDs([]int64{m1.ID, m2.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
}

func TestListMediaByIDsEmpty(t *testing.T) {
	db := newTestDB(t)

	items, err := db.ListMediaByIDs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if items != nil {
		t.Fatal("expected nil for empty IDs")
	}
}

func TestReplaceMedia(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	orig, err := db.CreateMedia(&models.Media{
		SiteID:       site.ID,
		Filename:     "old.jpg",
		OriginalName: "Original Photo.jpg",
		Path:         "media/old.jpg",
		MimeType:     "image/jpeg",
		SizeBytes:    1024,
		Width:        800,
		Height:       600,
		UploadedBy:   u.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	newMed := &models.Media{
		SiteID:       site.ID,
		Filename:     "new.jpg",
		OriginalName: "New Photo.jpg",
		Path:         "media/new.jpg",
		MimeType:     "image/jpeg",
		SizeBytes:    2048,
		Width:        1920,
		Height:       1080,
		UploadedBy:   u.ID,
	}

	res, err := db.ReplaceMedia(context.Background(), orig.ID, newMed)
	if err != nil {
		t.Fatal(err)
	}
	if res.OldPath != "media/old.jpg" {
		t.Fatalf("expected old path media/old.jpg, got %s", res.OldPath)
	}
	if newMed.ID != orig.ID {
		t.Fatalf("expected ID %d, got %d", orig.ID, newMed.ID)
	}

	// Verify media was updated
	updated, err := db.GetMedia(orig.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Filename != "new.jpg" {
		t.Fatalf("expected new.jpg, got %s", updated.Filename)
	}
	if updated.SizeBytes != 2048 {
		t.Fatalf("expected 2048, got %d", updated.SizeBytes)
	}
	if updated.Width != 1920 {
		t.Fatalf("expected 1920, got %d", updated.Width)
	}

	// Verify a version was created
	versions, err := db.ListMediaVersions(orig.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 1 {
		t.Fatalf("expected 1 version, got %d", len(versions))
	}
	v := versions[0]
	if v.Filename != "old.jpg" {
		t.Fatalf("expected old filename in version, got %s", v.Filename)
	}
	if v.SizeBytes != 1024 {
		t.Fatalf("expected 1024 in version, got %d", v.SizeBytes)
	}
}

func TestReplaceMediaNonexistent(t *testing.T) {
	db := newTestDB(t)
	_, err := db.ReplaceMedia(context.Background(), 99999, &models.Media{})
	if err == nil {
		t.Fatal("expected error for nonexistent media")
	}
}

func TestListMediaMissingThumbnails(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.CreateMedia(&models.Media{SiteID: site.ID, Filename: "a.jpg", MimeType: "image/jpeg", SizeBytes: 100, UploadedBy: u.ID})
	db.CreateMedia(&models.Media{SiteID: site.ID, Filename: "b.png", MimeType: "image/png", SizeBytes: 200, UploadedBy: u.ID})
	// Non-image should not appear
	db.CreateMedia(&models.Media{SiteID: site.ID, Filename: "doc.pdf", MimeType: "application/pdf", SizeBytes: 300, UploadedBy: u.ID})

	items, err := db.ListMediaMissingThumbnails(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 image items missing thumbnails, got %d", len(items))
	}
}

func TestMediaVersion(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	m, _ := db.CreateMedia(&models.Media{SiteID: site.ID, Filename: "v.jpg", MimeType: "image/jpeg", SizeBytes: 100, UploadedBy: u.ID})
	mv, err := db.CreateMediaVersion(&models.MediaVersion{
		MediaID:    m.ID,
		Version:    1,
		Filename:   "v1.jpg",
		Path:       "/media/v1.jpg",
		SizeBytes:  100,
		UploadedBy: u.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if mv.ID == 0 {
		t.Fatal("media version id is 0")
	}

	versions, err := db.ListMediaVersions(m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 1 {
		t.Fatalf("expected 1 version, got %d", len(versions))
	}
}
