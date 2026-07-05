package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
