package database

import "testing"

func TestGetSetting(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	if err := db.SetSetting(site.ID, "site_name", "My Site"); err != nil {
		t.Fatal(err)
	}

	val, err := db.GetSetting(site.ID, "site_name")
	if err != nil {
		t.Fatal(err)
	}
	if val != "My Site" {
		t.Fatalf("expected My Site, got %s", val)
	}
}

func TestGetAllSettings(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.SetSetting(site.ID, "k1", "v1")
	db.SetSetting(site.ID, "k2", "v2")

	settings, err := db.GetAllSettings(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(settings) != 2 {
		t.Fatalf("expected 2 settings, got %d", len(settings))
	}
	if settings["k1"] != "v1" {
		t.Fatalf("expected v1, got %s", settings["k1"])
	}
}

func TestDeleteSetting(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.SetSetting(site.ID, "k", "v")
	if err := db.DeleteSetting(site.ID, "k"); err != nil {
		t.Fatal(err)
	}

	_, err := db.GetSetting(site.ID, "k")
	if err == nil {
		t.Fatal("expected error after delete")
	}
}
