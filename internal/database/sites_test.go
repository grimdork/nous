package database

import "testing"

func TestCreateAndGetSite(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	if site.ID == 0 {
		t.Fatal("site id is 0")
	}
	if site.Name != "Test Site" {
		t.Fatalf("expected Test Site, got %s", site.Name)
	}

	got, err := db.GetSite(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != site.Name {
		t.Fatalf("expected %s, got %s", site.Name, got.Name)
	}
}

func TestGetSiteByDomain(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	createTestSite(t, db, u.ID)

	site, err := db.GetSiteByDomain("example.com")
	if err != nil {
		t.Fatal(err)
	}
	if site == nil {
		t.Fatal("site is nil")
	}
}

func TestListSites(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	createTestSite(t, db, u.ID)

	sites, err := db.ListSites()
	if err != nil {
		t.Fatal(err)
	}
	if len(sites) != 1 {
		t.Fatalf("expected 1 site, got %d", len(sites))
	}
}

func TestEnsureDefaultSiteCreatesWhenEmpty(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)

	site, err := db.EnsureDefaultSite("Auto Site", u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if site.Name != "Auto Site" {
		t.Fatalf("expected Auto Site, got %s", site.Name)
	}
}

func TestUpdateSite(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	if err := db.UpdateSite(site.ID, "Updated Name", "updated.example.com", "custom"); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetSite(site.ID)
	if got.Name != "Updated Name" {
		t.Fatalf("expected Updated Name, got %s", got.Name)
	}
	if got.Domain != "updated.example.com" {
		t.Fatalf("expected updated.example.com, got %s", got.Domain)
	}
	if got.Theme != "custom" {
		t.Fatalf("expected custom, got %s", got.Theme)
	}
}

func TestDeleteSite(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	if err := db.DeleteSite(site.ID); err != nil {
		t.Fatal(err)
	}

	_, err := db.GetSite(site.ID)
	if err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestEnsureDefaultSiteReturnsExisting(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	createTestSite(t, db, u.ID)

	site, err := db.EnsureDefaultSite("Should Not Create", u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if site.Name != "Test Site" {
		t.Fatalf("expected Test Site, got %s", site.Name)
	}
}

func TestThemeInUse(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	createTestSite(t, db, u.ID)

	inUse, err := db.ThemeInUse("core")
	if err != nil {
		t.Fatal(err)
	}
	if !inUse {
		t.Fatal("expected 'core' theme to be in use by default")
	}

	inUse, err = db.ThemeInUse("nonexistent")
	if err != nil {
		t.Fatal(err)
	}
	if inUse {
		t.Fatal("expected 'nonexistent' theme to not be in use")
	}
}
