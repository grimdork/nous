package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestLoginSuccess(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "POST", "/_admin/api/auth/login",
		`{"email":"admin@test.com","password":"adminpass"}`, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp loginResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Error != "" {
		t.Fatalf("unexpected error: %s", resp.Error)
	}
	if resp.UserID == 0 {
		t.Fatal("expected non-zero user ID")
	}
	if resp.Token == "" {
		t.Fatal("expected session token")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "POST", "/_admin/api/auth/login",
		`{"email":"admin@test.com","password":"wrongpass"}`, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", w.Code, w.Body.String())
	}
}

func TestLoginWrongEmail(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "POST", "/_admin/api/auth/login",
		`{"email":"nobody@test.com","password":"pass"}`, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", w.Code, w.Body.String())
	}
}

func TestLoginMissingFields(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "POST", "/_admin/api/auth/login",
		`{"email":"","password":""}`, "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestLoginInvalidBody(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "POST", "/_admin/api/auth/login",
		`not json`, "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestLoginMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/_admin/api/auth/login", "", "")
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

func TestMeAuthenticated(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/auth/me", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "admin@test.com") {
		t.Fatalf("expected admin email in response, got: %s", w.Body.String())
	}
}

func TestMeUnauthenticated(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/_admin/api/auth/me", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAuthUnknownEndpoint(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/auth/unknown", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}
