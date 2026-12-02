package database

import (
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestCreatePluginMessagePGXMode(t *testing.T) {
	db := newTestDB(t)
	user := createTestUser(t, db)
	site := createTestSite(t, db, user.ID)

	// Simulate pgx driver to verify the RETURNING id branch is used instead of LastInsertId.
	origDriver := db.Driver
	db.Driver = "pgx"
	t.Cleanup(func() { db.Driver = origDriver })

	id, err := db.CreatePluginMessage(&models.PluginMessage{
		SiteID:    site.ID,
		PluginID:  "contact",
		FromName:  "Bob",
		FromEmail: "bob@example.com",
		Subject:   "Hello",
		Body:      "World",
		RawData:   "{}",
		SenderIP:  "127.0.0.1",
		Status:    "unread",
		CreatedAt: models.TimestampNow(),
	})
	if err != nil {
		t.Fatalf("CreatePluginMessage in pgx mode failed: %v", err)
	}
	if id <= 0 {
		t.Fatalf("expected positive id, got %d", id)
	}

	var email string
	if err := db.QueryRowQ(`SELECT from_email FROM plugin_messages WHERE id = ? AND site_id = ?`, id, site.ID).Scan(&email); err != nil {
		t.Fatalf("querying inserted plugin message: %v", err)
	}
	if email != "bob@example.com" {
		t.Fatalf("unexpected email %q", email)
	}
}

func TestGetPublishedPageByPathSlugFallback(t *testing.T) {
	db := newTestDB(t)
	user := createTestUser(t, db)
	site := createTestSite(t, db, user.ID)

	_, err := db.CreatePage(&models.Page{
		SiteID:          site.ID,
		Type:            "page",
		Title:           "About",
		Slug:            "about",
		AuthorID:        user.ID,
		Status:          "published",
		CommentsEnabled: true,
	})
	if err != nil {
		t.Fatalf("CreatePage: %v", err)
	}

	got, err := db.GetPublishedPageByPath(site.ID, "/about/")
	if err != nil {
		t.Fatalf("GetPublishedPageByPath(/about/) failed: %v", err)
	}
	if got.Slug != "about" || !got.CommentsEnabled {
		t.Fatalf("unexpected page: %+v", got)
	}
}
