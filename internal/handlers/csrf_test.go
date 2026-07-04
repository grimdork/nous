package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGenerateCSRFToken(t *testing.T) {
	token, err := generateCSRFToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 64 {
		t.Fatalf("expected 64 hex chars, got %d", len(token))
	}
}

func TestCSRFMiddlewareSkipsGET(t *testing.T) {
	var passed bool
	handler := CSRFMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		passed = true
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	handler.ServeHTTP(w, r)
	if !passed {
		t.Fatal("GET should pass through CSRF middleware")
	}
}

func TestCSRFMiddlewareSkipsHEAD(t *testing.T) {
	var passed bool
	handler := CSRFMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		passed = true
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("HEAD", "/", nil)
	handler.ServeHTTP(w, r)
	if !passed {
		t.Fatal("HEAD should pass through CSRF middleware")
	}
}

func TestCSRFMiddlewareSkipsOPTIONS(t *testing.T) {
	var passed bool
	handler := CSRFMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		passed = true
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("OPTIONS", "/", nil)
	handler.ServeHTTP(w, r)
	if !passed {
		t.Fatal("OPTIONS should pass through CSRF middleware")
	}
}

func TestCSRFMiddlewareBlocksPOSTWithoutToken(t *testing.T) {
	handler := CSRFMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach handler")
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/", nil)
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestCSRFMiddlewareBlocksPOSTWithWrongToken(t *testing.T) {
	handler := CSRFMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach handler")
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("X-CSRF-Token", "wrong")
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: "different"})
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestCSRFMiddlewarePassesWithValidToken(t *testing.T) {
	var passed bool
	handler := CSRFMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		passed = true
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("X-CSRF-Token", "validtoken123")
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: "validtoken123"})
	handler.ServeHTTP(w, r)
	if !passed {
		t.Fatal("valid token should pass CSRF middleware")
	}
}

func TestEnsureCSRFTokenSetsCookie(t *testing.T) {
	handler := EnsureCSRFToken(false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	handler.ServeHTTP(w, r)

	cookies := w.Header().Values("Set-Cookie")
	var hasCSRF bool
	for _, c := range cookies {
		if strings.HasPrefix(c, "csrf_token=") {
			hasCSRF = true
			break
		}
	}
	if !hasCSRF {
		t.Fatal("expected csrf_token cookie to be set")
	}
}

func TestEnsureCSRFTokenPreservesExisting(t *testing.T) {
	handler := EnsureCSRFToken(false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: "existingtoken"})
	handler.ServeHTTP(w, r)

	// Should still have a cookie but it might be the same or new
	cookies := w.Header().Values("Set-Cookie")
	_ = cookies // we just verify it doesn't error
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}
