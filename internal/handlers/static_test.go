package handlers

import (
	"net/http"
	"testing"
)

func TestStaticFileServing(t *testing.T) {
	f := newTestFixture(t)
	w := f.request(t, "GET", "/_admin/static/style.css", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for static file, got %d", w.Code)
	}
}

func TestAdminJS(t *testing.T) {
	f := newTestFixture(t)
	w := f.request(t, "GET", "/_admin/static/admin.js", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}
