package database

import (
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestCreateAndGetMediaFolder(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	f, err := db.CreateMediaFolder(site.ID, "Photos", nil)
	if err != nil {
		t.Fatal(err)
	}
	if f.ID == 0 {
		t.Fatal("folder id is 0")
	}
	if f.Name != "Photos" {
		t.Fatalf("expected Photos, got %s", f.Name)
	}

	got, err := db.GetMediaFolder(f.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Photos" {
		t.Fatalf("expected Photos, got %s", got.Name)
	}
}

func TestCreateMediaFolderWithParent(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	parent, _ := db.CreateMediaFolder(site.ID, "Parent", nil)
	child, err := db.CreateMediaFolder(site.ID, "Child", &parent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if child.ParentID == nil || *child.ParentID != parent.ID {
		t.Fatalf("expected parent_id %d, got %v", parent.ID, child.ParentID)
	}
}

func TestListMediaFolders(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.CreateMediaFolder(site.ID, "F1", nil)
	db.CreateMediaFolder(site.ID, "F2", nil)

	folders, err := db.ListMediaFolders(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(folders) != 2 {
		t.Fatalf("expected 2 folders, got %d", len(folders))
	}
}

func TestUpdateMediaFolder(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	f, _ := db.CreateMediaFolder(site.ID, "Old Name", nil)
	if err := db.UpdateMediaFolder(f.ID, "New Name"); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetMediaFolder(f.ID)
	if got.Name != "New Name" {
		t.Fatalf("expected New Name, got %s", got.Name)
	}
}

func TestDeleteMediaFolder(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	f, _ := db.CreateMediaFolder(site.ID, "To Delete", nil)
	if err := db.DeleteMediaFolder(f.ID); err != nil {
		t.Fatal(err)
	}

	_, err := db.GetMediaFolder(f.ID)
	if err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestDeleteMediaFolderDetachesMedia(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	f, _ := db.CreateMediaFolder(site.ID, "Folder", nil)
	fid := f.ID
	med, _ := db.CreateMedia(&models.Media{
		SiteID: site.ID, FolderID: &fid, Filename: "test.jpg",
		MimeType: "image/jpeg", SizeBytes: 100, UploadedBy: u.ID,
	})

	if err := db.DeleteMediaFolder(f.ID); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetMedia(med.ID)
	if got.FolderID != nil {
		t.Fatal("expected folder_id to be NULL after folder delete")
	}
}

func TestDeleteMediaFolderReparentsChildren(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	parent, _ := db.CreateMediaFolder(site.ID, "Parent", nil)
	child, _ := db.CreateMediaFolder(site.ID, "Child", &parent.ID)
	grandchild, _ := db.CreateMediaFolder(site.ID, "Grandchild", &child.ID)

	// Delete the middle folder (child) — grandchild should be reparented to parent
	if err := db.DeleteMediaFolder(child.ID); err != nil {
		t.Fatal(err)
	}

	// Grandchild should now have parent's ID
	gc, _ := db.GetMediaFolder(grandchild.ID)
	if gc.ParentID == nil || *gc.ParentID != parent.ID {
		t.Fatalf("expected grandchild parent_id %d, got %v", parent.ID, gc.ParentID)
	}
}
