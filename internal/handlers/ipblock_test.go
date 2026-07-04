package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestIPBlockerNotBlocked(t *testing.T) {
	f := newTestFixture(t)
	blocker := NewIPBlocker(f.db)
	if blocker.IsBlocked("10.0.0.1") {
		t.Fatal("expected 10.0.0.1 not to be blocked")
	}
}

func TestIPBlockerBlocked(t *testing.T) {
	f := newTestFixture(t)
	blocker := NewIPBlocker(f.db)

	f.db.CreateIPBlock("10.0.0.2", "test block", nil)

	if !blocker.IsBlocked("10.0.0.2") {
		t.Fatal("expected 10.0.0.2 to be blocked")
	}
}

func TestIPBlockerCache(t *testing.T) {
	f := newTestFixture(t)
	blocker := NewIPBlocker(f.db)

	f.db.CreateIPBlock("10.0.0.3", "cached", nil)
	blocker.IsBlocked("10.0.0.3")

	// Delete from DB, cache should still return blocked
	f.db.DeleteIPBlock("10.0.0.3")
	if !blocker.IsBlocked("10.0.0.3") {
		t.Fatal("expected cached block to still be active")
	}
}

func TestIPBlockerExpired(t *testing.T) {
	f := newTestFixture(t)
	blocker := NewIPBlocker(f.db)

	past, _ := models.ParseTimestamp("2020-01-01T00:00:00Z")
	f.db.CreateIPBlock("10.0.0.4", "expired", &past)

	if blocker.IsBlocked("10.0.0.4") {
		t.Fatal("expected expired block to not block")
	}
}

func TestIPBlockerMiddlewareNotBlocked(t *testing.T) {
	f := newTestFixture(t)
	blocker := NewIPBlocker(f.db)

	handler := blocker.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.10:12345"
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestIPBlockerMiddlewareBlocked(t *testing.T) {
	f := newTestFixture(t)
	blocker := NewIPBlocker(f.db)

	f.db.CreateIPBlock("10.0.0.20", "blocked", nil)

	handler := blocker.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach handler")
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.20:12345"
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}
