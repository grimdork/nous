package handlers

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestRateLimiterAllows(t *testing.T) {
	rl := newRateLimiter(100, 200)
	if !rl.allow("10.0.0.1") {
		t.Fatal("expected allow")
	}
}

func TestRateLimiterBlocks(t *testing.T) {
	rl := newRateLimiter(1, 1)
	if !rl.allow("10.0.0.2") {
		t.Fatal("expected first request to be allowed")
	}
	if rl.allow("10.0.0.2") {
		t.Fatal("expected second request to be blocked")
	}
}

func TestRateLimiterPerIP(t *testing.T) {
	rl := newRateLimiter(1, 1)
	if !rl.allow("10.0.0.1") {
		t.Fatal("expected 10.0.0.1 first to be allowed")
	}
	// Different IP should still be allowed
	if !rl.allow("10.0.0.2") {
		t.Fatal("expected 10.0.0.2 to be allowed")
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	handler := RateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.1:12345"
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestRateLimiterConcurrentSafe(t *testing.T) {
	rl := newRateLimiter(100, 100)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rl.allow("10.0.0.1")
		}()
	}
	wg.Wait()
}
