package handlers

import (
	"net/http"
	"testing"
)

func TestPublishMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/publish", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPublishNonEditor(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Change user role to contributor (cannot publish)
	f.db.UpdateUserRole(f.userID, "contributor")

	w := f.request(t, "POST", "/_admin/api/publish", "", token)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", w.Code, w.Body.String())
	}
}
