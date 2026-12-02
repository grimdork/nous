package publisher

import (
	"testing"

	"github.com/grimdork/nous/internal/database"
)

func TestMatchFooterType(t *testing.T) {
	tests := []struct {
		filter   string
		pageType string
		want     bool
	}{
		{"", "page", true},
		{"page", "page", true},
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

func TestLoadFooter(t *testing.T) {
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

	db.SetSetting(site.ID, "site_footer", "<p>Footer content</p>")
	db.SetSetting(site.ID, "footer_page_types", "page,post")

	html, filter := p.loadFooter(site.ID)
	if string(html) != "<p>Footer content</p>" {
		t.Fatalf("expected footer HTML, got %s", string(html))
	}
	if filter != "page,post" {
		t.Fatalf("expected filter 'page,post', got %s", filter)
	}
}
