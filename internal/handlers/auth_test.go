package handlers

import (
	"net/http"
	"strings"
	"testing"
)

func TestLoginPage(t *testing.T) {
	f := newTestFixture(t)
	w := f.request(t, "GET", "/_admin/login", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Login") {
		t.Fatal("expected Login in response body")
	}
}

func TestLoginAPIShouldFailBadPassword(t *testing.T) {
	f := newTestFixture(t)
	body := `{"email":"admin@test.com","password":"wrong"}`
	w := f.request(t, "POST", "/_admin/api/auth/login", body, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAdminIndexRedirectsWhenUnauthenticated(t *testing.T) {
	f := newTestFixture(t)
	w := f.request(t, "GET", "/_admin/", "", "")
	if w.Code != http.StatusFound {
		t.Fatalf("expected 302 redirect, got %d", w.Code)
	}
}

func TestAdminIndexWhenAuthenticated(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)
	w := f.request(t, "GET", "/_admin/", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestLogout(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/auth/logout", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestMeEndpoint(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/auth/me", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "admin@test.com") {
		t.Fatalf("expected admin@test.com in response, got %s", w.Body.String())
	}
}

func TestMeEndpointUnauthenticated(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/_admin/api/auth/me", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAdminAPIAuthRequired(t *testing.T) {
	f := newTestFixture(t)
	w := f.request(t, "GET", "/_admin/api/pages", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d (body: %s)", w.Code, w.Body.String())
	}
}
