package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServeSiteMedia(t *testing.T) {
	f := newTestFixture(t)

	mediaDir := filepath.Join(f.cfg.DataDir, "sites", itos(f.siteID), "media")
	if err := os.MkdirAll(mediaDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mediaDir, "test.txt"), []byte("media content"), 0644); err != nil {
		t.Fatal(err)
	}

	w := f.request(t, "GET", "/_media/test.txt", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w.Body.String() != "media content" {
		t.Fatalf("expected 'media content', got %q", w.Body.String())
	}
}

func TestServeSiteMediaNotFound(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/_media/nonexistent.txt", "", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestServeSiteMediaTraversal(t *testing.T) {
	f := newTestFixture(t)

	r := httptest.NewRequest("GET", "/_media/../foo.txt", nil)
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	f.handler.serveSiteMedia(w, r, f.siteID)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for path traversal, got %d: %s", w.Code, w.Body.String())
	}
}

func TestServeSiteMediaHotlinkBlocked(t *testing.T) {
	f := newTestFixture(t)

	mediaDir := filepath.Join(f.cfg.DataDir, "sites", itos(f.siteID), "media")
	os.MkdirAll(mediaDir, 0755)
	os.WriteFile(filepath.Join(mediaDir, "protected.jpg"), []byte("protected"), 0644)

	f.db.SetSetting(f.siteID, "hotlink_domains", "allowed.com")
	f.db.SetSetting(f.siteID, "site_name", "Test")

	r := httptest.NewRequest("GET", "/_media/protected.jpg", nil)
	r.Header.Set("Referer", "https://evil.com/page")
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for hotlinked request, got %d: %s", w.Code, w.Body.String())
	}
}

func TestServeSiteMediaHotlinkAllowed(t *testing.T) {
	f := newTestFixture(t)

	mediaDir := filepath.Join(f.cfg.DataDir, "sites", itos(f.siteID), "media")
	os.MkdirAll(mediaDir, 0755)
	os.WriteFile(filepath.Join(mediaDir, "allowed.jpg"), []byte("allowed"), 0644)

	f.db.SetSetting(f.siteID, "hotlink_domains", "test.example.com")

	w := f.request(t, "GET", "/_media/allowed.jpg", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for allowed domain, got %d: %s", w.Code, w.Body.String())
	}
}

func TestServeStaticAdminJS(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/_admin/static/admin.js", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestServeStaticAdminStyleCSS(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/_admin/static/style.css", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestServeStaticAdminContentCSS(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/_admin/static/content.css", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestServePublicWelcome(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Welcome to Nous") {
		t.Fatalf("expected welcome page, got %s", w.Body.String())
	}
}

func TestServePublicWithIndexHTML(t *testing.T) {
	f := newTestFixture(t)

	publicDir := filepath.Join(f.cfg.DataDir, "sites", itos(f.siteID), "public")
	if err := os.MkdirAll(publicDir, 0755); err != nil {
		t.Fatal(err)
	}
	indexHTML := "<html><body>Published Site</body></html>"
	if err := os.WriteFile(filepath.Join(publicDir, "index.html"), []byte(indexHTML), 0644); err != nil {
		t.Fatal(err)
	}

	w := f.request(t, "GET", "/", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Published Site") {
		t.Fatalf("expected published site content, got %s", w.Body.String())
	}
}

func TestResolveSiteIDByHost(t *testing.T) {
	f := newTestFixture(t)

	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"

	siteID := f.handler.resolveSiteID(r)
	if siteID != f.siteID {
		t.Fatalf("expected site ID %d, got %d", f.siteID, siteID)
	}
}

func TestResolveSiteIDMultiSite(t *testing.T) {
	f := newTestFixture(t)

	// Create a second site with a different domain
	site2, err := f.db.CreateSite("Second Site", "other.example.com", f.userID)
	if err != nil {
		t.Fatal(err)
	}

	// Request to first site's domain should return first site ID
	r1 := httptest.NewRequest("GET", "/", nil)
	r1.Host = "test.example.com"
	r1.RemoteAddr = "127.0.0.1:12345"
	id1 := f.handler.resolveSiteID(r1)
	if id1 != f.siteID {
		t.Fatalf("expected site ID %d for test.example.com, got %d", f.siteID, id1)
	}

	// Request to second site's domain should return second site ID
	r2 := httptest.NewRequest("GET", "/", nil)
	r2.Host = "other.example.com"
	r2.RemoteAddr = "127.0.0.1:12345"
	id2 := f.handler.resolveSiteID(r2)
	if id2 != site2.ID {
		t.Fatalf("expected site ID %d for other.example.com, got %d", site2.ID, id2)
	}

	// Unknown domain should fall back to first site (alphabetical by name: "Second Site" < "Test Site")
	r3 := httptest.NewRequest("GET", "/", nil)
	r3.Host = "unknown.com"
	r3.RemoteAddr = "127.0.0.1:12345"
	id3 := f.handler.resolveSiteID(r3)
	if id3 != site2.ID {
		t.Fatalf("expected fallback to site ID %d, got %d", site2.ID, id3)
	}
}

func TestResolveSiteIDByHostFallback(t *testing.T) {
	f := newTestFixture(t)

	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "unknown.example.com"
	r.RemoteAddr = "127.0.0.1:12345"

	siteID := f.handler.resolveSiteID(r)
	// Falls back to the only site in the DB
	if siteID != f.siteID {
		t.Fatalf("expected site ID %d (fallback), got %d", f.siteID, siteID)
	}
}

func TestPostsListWithTag(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create a tag
	w := f.request(t, "POST", "/_admin/api/tags?site_id="+itos(f.siteID),
		`{"name":"Golang","slug":"golang"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating tag, got %d: %s", w.Code, w.Body.String())
	}

	// Create a published post with the tag
	w2 := f.request(t, "POST", "/_admin/api/pages?site_id="+itos(f.siteID),
		`{"title":"Go Post","slug":"go-post","type":"post","status":"published","content":"<p>Go</p>","tag_ids":[1]}`,
		token)
	if w2.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating post, got %d: %s", w2.Code, w2.Body.String())
	}

	w3 := f.request(t, "GET", "/_posts?tag=golang", "", "")
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w3.Code, w3.Body.String())
	}
	if !strings.Contains(w3.Body.String(), "Go Post") {
		t.Fatalf("expected tagged post in response, got %s", w3.Body.String())
	}
}

func TestPostsListLoadMore(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create 6 posts (default limit is 5) to trigger load-more
	for i := 1; i <= 6; i++ {
		w := f.request(t, "POST", "/_admin/api/pages?site_id="+itos(f.siteID),
			`{"title":"Post `+itos(int64(i))+`","slug":"post-`+itos(int64(i))+`","type":"post","status":"published","content":"<p>Content</p>"}`,
			token)
		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201 creating post %d, got %d: %s", i, w.Code, w.Body.String())
		}
	}

	w := f.request(t, "GET", "/_posts", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Load more") {
		t.Fatalf("expected load-more button, got %s", w.Body.String())
	}
}

func TestPostsListWithCategoryNoResults(t *testing.T) {
	f := newTestFixture(t)

	// No posts exist for category=tech
	w := f.request(t, "GET", "/_posts?category=tech", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "No posts found for this filter") {
		t.Fatalf("expected no-posts message, got %s", w.Body.String())
	}
}
