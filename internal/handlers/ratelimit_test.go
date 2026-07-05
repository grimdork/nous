package handlers

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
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

func TestRateLimiterTokenRefill(t *testing.T) {
	rl := newRateLimiter(5, 5, 50*time.Millisecond)

	// Deplete all tokens
	for i := 0; i < 5; i++ {
		if !rl.allow("10.0.0.1") {
			t.Fatalf("expected request %d to be allowed", i+1)
		}
	}

	// Next should be blocked immediately
	if rl.allow("10.0.0.1") {
		t.Fatal("expected request after depletion to be blocked")
	}

	// Wait for refill
	time.Sleep(60 * time.Millisecond)

	if !rl.allow("10.0.0.1") {
		t.Fatal("expected token refill to allow request")
	}
}

func TestRateLimiterTokenRefillBelowInterval(t *testing.T) {
	rl := newRateLimiter(5, 10, 50*time.Millisecond)

	for i := 0; i < 10; i++ {
		rl.allow("10.0.0.1")
	}

	// Sleep just below interval — no refill
	time.Sleep(40 * time.Millisecond)
	if rl.allow("10.0.0.1") {
		t.Fatal("expected block when elapsed < interval")
	}
}

func TestRateLimiterTokenRefillMultipleIntervals(t *testing.T) {
	rl := newRateLimiter(5, 10, 50*time.Millisecond)

	for i := 0; i < 10; i++ {
		rl.allow("10.0.0.1")
	}

	// Sleep 3 intervals — should refill enough to allow multiple requests
	time.Sleep(160 * time.Millisecond)
	allowed := 0
	for i := 0; i < 20; i++ {
		if rl.allow("10.0.0.1") {
			allowed++
		}
	}
	if allowed < 5 {
		t.Fatalf("expected at least 5 allowed after 3 intervals, got %d", allowed)
	}
	if allowed > 10 {
		t.Fatalf("expected at most 10 allowed (burst cap), got %d", allowed)
	}
}

func TestRateLimitMiddleware429(t *testing.T) {
	handler := RateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Send 61 requests; with burst=60 the 61st should get 429
	var lastCode int
	for i := 0; i < 61; i++ {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "10.0.0.1:12345"
		handler.ServeHTTP(w, r)
		lastCode = w.Code
	}
	if lastCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on 61st request, got %d", lastCode)
	}
}

func TestRateLimiterCleanup(t *testing.T) {
	rl := newRateLimiter(1, 1)

	// Create a bucket
	rl.allow("10.0.0.1")

	if _, ok := rl.buckets["10.0.0.1"]; !ok {
		t.Fatal("expected bucket to exist")
	}

	// Age the bucket past cleanup interval
	rl.buckets["10.0.0.1"].lastCheck = time.Now().Add(-2 * cleanupInterval)

	rl.cleanupExpired()

	if _, ok := rl.buckets["10.0.0.1"]; ok {
		t.Fatal("expected old bucket to be cleaned up")
	}

	// Recent bucket should survive
	rl.allow("10.0.0.2")
	rl.cleanupExpired()
	if _, ok := rl.buckets["10.0.0.2"]; !ok {
		t.Fatal("expected recent bucket to survive cleanup")
	}
}

func TestRateLimiterConcurrentCleanup(t *testing.T) {
	rl := newRateLimiter(10, 10, 50*time.Millisecond)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rl.allow("10.0.0.1")
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			rl.cleanupExpired()
		}()
	}
	wg.Wait()
}
