package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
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

func TestIPBlockerCleanup(t *testing.T) {
	f := newTestFixture(t)
	blocker := NewIPBlocker(f.db)

	// Create a cached block that never expires
	f.db.CreateIPBlock("10.0.0.5", "permanent", nil)
	blocker.IsBlocked("10.0.0.5") // populate cache

	// Create a cached block with past expiry
	past, _ := models.ParseTimestamp("2020-01-01T00:00:00Z")
	f.db.CreateIPBlock("10.0.0.6", "expired", &past)
	blocker.IsBlocked("10.0.0.6") // populate cache

	// Force cleanup: cached expired entry should be evicted
	blocker.cleanupExpired()

	// Permanent block should still be in cache
	if !blocker.IsBlocked("10.0.0.5") {
		t.Fatal("expected permanent block to survive cleanup")
	}

	// Expired block should not be in cache and not in DB (it was expired)
	if blocker.IsBlocked("10.0.0.6") {
		t.Fatal("expected expired block to be cleared by cleanup")
	}
}

func TestIPBlockerConcurrent(t *testing.T) {
	f := newTestFixture(t)
	blocker := NewIPBlocker(f.db)

	f.db.CreateIPBlock("10.0.0.7", "concurrent", nil)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			blocker.IsBlocked("10.0.0.7")
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			blocker.cleanupExpired()
		}()
	}
	wg.Wait()
}

func TestIPBlockerConcurrentUpdates(t *testing.T) {
	f := newTestFixture(t)
	blocker := NewIPBlocker(f.db)

	var wg sync.WaitGroup
	// Concurrently create, check, and delete IP blocks
	for i := 0; i < 20; i++ {
		ip := fmt.Sprintf("10.0.0.%d", i+100)

		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			f.db.CreateIPBlock(ip, "concurrent-test", nil)
		}(ip)

		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			blocker.IsBlocked(ip)
		}(ip)

		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			blocker.cleanupExpired()
		}(ip)
	}

	wg.Wait()

	// After all the concurrent activity, some IPs should be in the cache
	// Verify the blocker is still usable (no panics, deadlocks)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			ip := fmt.Sprintf("10.0.0.%d", i+100)
			f.db.DeleteIPBlock(ip)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			blocker.IsBlocked(fmt.Sprintf("10.0.0.%d", i+100))
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		blocker.cleanupExpired()
	}()

	wg.Wait()
}

func TestIPBlockerDBError(t *testing.T) {
	f := newTestFixture(t)
	blocker := NewIPBlocker(f.db)

	// Close the underlying DB to cause query errors
	f.db.Close()

	// Should return false (not blocked) gracefully on DB error
	if blocker.IsBlocked("10.0.0.8") {
		t.Fatal("expected IsBlocked to return false when DB is closed")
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
