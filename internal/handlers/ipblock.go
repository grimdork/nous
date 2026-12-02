package handlers

import (
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/database"
)

type IPBlocker struct {
	db       *database.DB
	mu       sync.RWMutex
	cache    map[string]time.Time
	stop     chan struct{}
	stopOnce sync.Once
}

func NewIPBlocker(db *database.DB) *IPBlocker {
	b := &IPBlocker{
		db:    db,
		cache: make(map[string]time.Time),
		stop:  make(chan struct{}),
	}
	go b.cleanup()
	return b
}

func (b *IPBlocker) Stop() {
	b.stopOnce.Do(func() { close(b.stop) })
}

func (b *IPBlocker) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			b.cleanupExpired()
		case <-b.stop:
			return
		}
	}
}

func (b *IPBlocker) cleanupExpired() {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	for ip, expires := range b.cache {
		if !expires.IsZero() && expires.Before(now) {
			delete(b.cache, ip)
		}
	}
}

func (b *IPBlocker) IsBlocked(ip string) bool {
	b.mu.RLock()
	expires, ok := b.cache[ip]
	b.mu.RUnlock()

	if ok && (expires.IsZero() || expires.After(time.Now())) {
		return true
	}

	block, err := b.db.GetActiveIPBlock(ip)
	if err != nil || block == nil {
		return false
	}

	b.mu.Lock()
	if block.ExpiresAt != nil && !block.ExpiresAt.IsZero() {
		b.cache[ip] = block.ExpiresAt.Time
	} else {
		b.cache[ip] = time.Time{}
	}
	b.mu.Unlock()

	return true
}

func (b *IPBlocker) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if b.IsBlocked(ip) {
			fx.Flogln(os.Stderr, "Blocked request from {}", ip)
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
