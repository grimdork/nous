package database

import (
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestNavbarCRUD(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	nav, err := db.CreateNavbar("Main Nav", site.ID, "")
	if err != nil {
		t.Fatal(err)
	}

	items, err := db.ListNavbars(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 navbar, got %d", len(items))
	}

	if err := db.DeleteNavbar(site.ID, nav.ID); err != nil {
		t.Fatal(err)
	}

	items, _ = db.ListNavbars(site.ID)
	if len(items) != 0 {
		t.Fatal("expected 0 navbars after delete")
	}
}

func TestNavbarItemCRUD(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	nav, _ := db.CreateNavbar("Nav", site.ID, "")
	item, err := db.CreateNavbarItem(&models.NavbarItem{
		NavbarID:  nav.ID,
		Label:     "Home",
		URL:       "/",
		SortOrder: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.ID == 0 {
		t.Fatal("navbar item id is 0")
	}

	items, err := db.ListNavbarItems(nav.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	if err := db.DeleteNavbarItem(site.ID, item.ID); err != nil {
		t.Fatal(err)
	}
}

func TestGetNavbar(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	nav, _ := db.CreateNavbar("Get Test", site.ID, "page")
	got, err := db.GetNavbar(site.ID, nav.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Get Test" {
		t.Fatalf("expected Get Test, got %s", got.Name)
	}
	if got.PageTypeFilter != "page" {
		t.Fatalf("expected page, got %s", got.PageTypeFilter)
	}
}

func TestUpdateNavbar(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	nav, _ := db.CreateNavbar("Old", site.ID, "")
	if err := db.UpdateNavbar(site.ID, nav.ID, "New", "post"); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetNavbar(site.ID, nav.ID)
	if got.Name != "New" || got.PageTypeFilter != "post" {
		t.Fatalf("expected New/post, got %s/%s", got.Name, got.PageTypeFilter)
	}
}

func TestGetNavbarItem(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	nav, _ := db.CreateNavbar("Nav", site.ID, "")
	item, _ := db.CreateNavbarItem(&models.NavbarItem{
		NavbarID: nav.ID, Label: "About", URL: "/about", SortOrder: 1,
	})

	got, err := db.GetNavbarItem(site.ID, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Label != "About" {
		t.Fatalf("expected About, got %s", got.Label)
	}
}

func TestUpdateNavbarItem(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	nav, _ := db.CreateNavbar("Nav", site.ID, "")
	item, _ := db.CreateNavbarItem(&models.NavbarItem{
		NavbarID: nav.ID, Label: "Old", URL: "/old", SortOrder: 1,
	})

	item.Label = "New"
	item.URL = "/new"
	if err := db.UpdateNavbarItem(site.ID, item); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetNavbarItem(site.ID, item.ID)
	if got.Label != "New" || got.URL != "/new" {
		t.Fatalf("expected New//new, got %s/%s", got.Label, got.URL)
	}
}
