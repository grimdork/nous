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

func TestPublishNonAdmin(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Change user role to non-admin
	f.db.UpdateUserRole(f.userID, "editor")

	w := f.request(t, "POST", "/_admin/api/publish", "", token)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", w.Code, w.Body.String())
	}
}
