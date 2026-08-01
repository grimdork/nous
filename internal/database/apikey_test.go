package database

import (
	"testing"
)

func TestCreateAPIKey(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	key, secret, err := db.CreateAPIKey(u.ID, site.ID, "Test Key")
	if err != nil {
		t.Fatal(err)
	}
	if key.ID == 0 {
		t.Fatal("api key id is 0")
	}
	if key.Name != "Test Key" {
		t.Fatalf("expected Test Key, got %s", key.Name)
	}
	if key.KeyPrefix == "" {
		t.Fatal("key prefix is empty")
	}
	if secret == "" {
		t.Fatal("secret is empty")
	}
	// Secret should be prefix + rest (64 hex chars total)
	if len(secret) != 64 {
		t.Fatalf("expected 64-char secret, got %d", len(secret))
	}
	if secret[:8] != key.KeyPrefix {
		t.Fatalf("expected prefix %s, got %s", key.KeyPrefix, secret[:8])
	}
}

func TestGetAPIKeyBySecret(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	_, secret, err := db.CreateAPIKey(u.ID, site.ID, "Lookup Key")
	if err != nil {
		t.Fatal(err)
	}

	key, err := db.GetAPIKeyBySecret(secret)
	if err != nil {
		t.Fatal(err)
	}
	if key.Name != "Lookup Key" {
		t.Fatalf("expected Lookup Key, got %s", key.Name)
	}
}

func TestGetAPIKeyInvalidSecret(t *testing.T) {
	db := newTestDB(t)

	_, err := db.GetAPIKeyBySecret("short")
	if err == nil {
		t.Fatal("expected error for short secret")
	}
}

func TestListAPIKeys(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.CreateAPIKey(u.ID, site.ID, "K1")
	db.CreateAPIKey(u.ID, site.ID, "K2")

	keys, err := db.ListAPIKeys(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(keys))
	}
}

func TestDeleteAPIKey(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	key, _, _ := db.CreateAPIKey(u.ID, site.ID, "To Delete")
	if err := db.DeleteAPIKey(key.SiteID, key.ID); err != nil {
		t.Fatal(err)
	}

	keys, _ := db.ListAPIKeys(site.ID)
	if len(keys) != 0 {
		t.Fatal("expected 0 keys after delete")
	}
}

func TestToggleAPIKey(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	key, secret, _ := db.CreateAPIKey(u.ID, site.ID, "Toggle Me")

	// Disable
	if err := db.ToggleAPIKey(key.SiteID, key.ID, false); err != nil {
		t.Fatal(err)
	}

	// Should not be retrievable by secret
	_, err := db.GetAPIKeyBySecret(secret)
	if err == nil {
		t.Fatal("expected error for disabled key")
	}

	// Re-enable
	if err := db.ToggleAPIKey(key.SiteID, key.ID, true); err != nil {
		t.Fatal(err)
	}

	got, err := db.GetAPIKeyBySecret(secret)
	if err != nil {
		t.Fatal("expected success for re-enabled key")
	}
	if got.Name != "Toggle Me" {
		t.Fatalf("expected Toggle Me, got %s", got.Name)
	}
}
