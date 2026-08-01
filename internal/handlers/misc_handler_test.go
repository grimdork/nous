package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "PATCH", "/_admin/api/api-keys?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

func TestClientIPFromXForwardedFor(t *testing.T) {
	body := `{"email":"admin@test.com","password":"wrong"}`
	r := httptest.NewRequest("POST", "/_admin/api/auth/login", bytes.NewReader([]byte(body)))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Forwarded-For", "10.0.0.1")
	r.RemoteAddr = "192.0.2.10:12345"
	r.Host = "test.example.com"
	w := httptest.NewRecorder()
	handler := RecoveryMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if ip != "192.0.2.10" {
			t.Fatalf("expected 192.0.2.10, got %s", ip)
		}
		w.WriteHeader(http.StatusOK)
	}))
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestClientIPFromXRealIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-Real-IP", "10.0.0.2")
	r.RemoteAddr = "192.0.2.11:12345"
	ip := clientIP(r)
	if ip != "192.0.2.11" {
		t.Fatalf("expected 192.0.2.11, got %s", ip)
	}
}

func TestClientIPFromRemoteAddr(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.3:12345"
	ip := clientIP(r)
	if ip != "10.0.0.3" {
		t.Fatalf("expected 10.0.0.3, got %s", ip)
	}
}
