package database

import (
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestCreateAndGetTag(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	tag, err := db.CreateTag("Golang", "golang", site.ID)
	if err != nil {
		t.Fatal(err)
	}

	got, err := db.GetTag(tag.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Golang" {
		t.Fatalf("expected Golang, got %s", got.Name)
	}
}

func TestListTags(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.CreateTag("T1", "t1", site.ID)
	db.CreateTag("T2", "t2", site.ID)

	tags, err := db.ListTags(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 {
		t.Fatalf("expected 2 tags, got %d", len(tags))
	}
}

func TestUpdateTag(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	tag, _ := db.CreateTag("Old", "old", site.ID)
	if err := db.UpdateTag(tag.ID, "New", "new"); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetTag(tag.ID)
	if got.Name != "New" || got.Slug != "new" {
		t.Fatalf("expected New/new, got %s/%s", got.Name, got.Slug)
	}
}

func TestListUsedTags(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	tag, _ := db.CreateTag("Used", "used", site.ID)
	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Post", Slug: "post",
		Status: "published", AuthorID: u.ID, Template: "default",
	})
	db.SetPageTags(page.ID, []int64{tag.ID})

	tags, err := db.ListUsedTags(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 1 {
		t.Fatalf("expected 1 used tag, got %d", len(tags))
	}
	if tags[0].Name != "Used" {
		t.Fatalf("expected Used, got %s", tags[0].Name)
	}
}

func TestDeleteTag(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	tag, _ := db.CreateTag("To Delete", "to-delete", site.ID)
	if err := db.DeleteTag(tag.ID); err != nil {
		t.Fatal(err)
	}

	_, err := db.GetTag(tag.ID)
	if err == nil {
		t.Fatal("expected error after delete")
	}
}
