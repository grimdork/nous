package handlers

import (
	"net/http"
	"sync"
	"time"
)

const cleanupInterval = 5 * time.Minute

type rateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	rate     int
	burst    int
	interval time.Duration
	stop     chan struct{}
	stopOnce sync.Once
}

type bucket struct {
	tokens    int
	lastCheck time.Time
}

func newRateLimiter(rate, burst int, interval ...time.Duration) *rateLimiter {
	d := time.Second
	if len(interval) > 0 {
		d = interval[0]
	}
	rl := &rateLimiter{
		buckets:  make(map[string]*bucket),
		rate:     rate,
		burst:    burst,
		interval: d,
		stop:     make(chan struct{}),
	}
	go rl.cleanupLoop()
	return rl
}

func (rl *rateLimiter) Stop() {
	rl.stopOnce.Do(func() { close(rl.stop) })
}

func (rl *rateLimiter) cleanupLoop() {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			rl.cleanupExpired()
		case <-rl.stop:
			return
		}
	}
}

func (rl *rateLimiter) cleanupExpired() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	for ip, b := range rl.buckets {
		if time.Since(b.lastCheck) > cleanupInterval {
			delete(rl.buckets, ip)
		}
	}
}

func (rl *rateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, ok := rl.buckets[ip]
	if !ok {
		rl.buckets[ip] = &bucket{tokens: rl.burst - 1, lastCheck: time.Now()}
		return true
	}

	elapsed := time.Since(b.lastCheck)
	b.lastCheck = time.Now()

	refill := int(elapsed/rl.interval) * rl.rate
	b.tokens += refill
	if b.tokens > rl.burst {
		b.tokens = rl.burst
	}

	if b.tokens <= 0 {
		return false
	}

	b.tokens--
	return true
}

func RateLimitMiddleware(next http.Handler) http.Handler {
	rl := newRateLimiter(30, 60)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if !rl.allow(ip) {
			http.Error(w, "429 Too Many Requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
