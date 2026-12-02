package publisher

import (
	"testing"

	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

func TestLoadNavbars(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}

	user, _ := db.CreateUser("admin@test.com", "hash", "Admin", "admin")
	site, _ := db.CreateSite("Test", "example.com", user.ID)
	p := newTestPublisher(t, db)

	nav, _ := db.CreateNavbar("Main", site.ID, "page,post")
	db.CreateNavbarItem(&models.NavbarItem{
		NavbarID:  nav.ID,
		Label:     "Home",
		URL:       "/",
		SortOrder: 1,
	})

	result := p.loadNavbars(site.ID, "page")
	if len(result) != 1 {
		t.Fatalf("expected 1 navbar, got %d", len(result))
	}
	if len(result[0].Items) != 1 {
		t.Fatalf("expected 1 navbar item, got %d", len(result[0].Items))
	}

	result = p.loadNavbars(site.ID, "blog")
	if len(result) != 0 {
		t.Fatalf("expected 0 navbars for 'blog', got %d", len(result))
	}
}

func TestMatchNavbarType(t *testing.T) {
	tests := []struct {
		filter   string
		pageType string
		want     bool
	}{
		{"", "page", true},
		{"page", "page", true},
		{"page", "post", false},
		{"page,post", "post", true},
		{"page,post", "blog", false},
	}
	for _, tc := range tests {
		got := matchPageTypeFilter(tc.filter, tc.pageType)
		if got != tc.want {
			t.Fatalf("matchPageTypeFilter(%q, %q) = %v, want %v", tc.filter, tc.pageType, got, tc.want)
		}
	}
}
