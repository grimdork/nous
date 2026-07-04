package database

import "testing"

func TestSidebarCRUD(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	sb, err := db.CreateSidebar("Sidebar 1", "<p>Content</p>", "html", site.ID, 0)
	if err != nil {
		t.Fatal(err)
	}

	sidebars, err := db.ListSidebars(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sidebars) != 1 {
		t.Fatalf("expected 1 sidebar, got %d", len(sidebars))
	}

	if err := db.DeleteSidebar(sb.ID); err != nil {
		t.Fatal(err)
	}
}
