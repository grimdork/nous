package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func TestAPIKeyBearerAuth(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/api-keys?site_id="+itos(f.siteID), `{"name":"Bearer Test"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("creating apikey: %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}

	r := httptest.NewRequest("GET", "/_admin/api/pages?site_id="+itos(f.siteID), nil)
	r.Header.Set("Authorization", "Bearer "+resp.Secret)
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: f.csrfToken})
	r.Header.Set("X-CSRF-Token", f.csrfToken)
	w2 := httptest.NewRecorder()
	f.mux.ServeHTTP(w2, r)

	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 with Bearer auth, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestAPIKeyBearerAuthInvalid(t *testing.T) {
	f := newTestFixture(t)

	r := httptest.NewRequest("GET", "/_admin/api/pages?site_id="+itos(f.siteID), nil)
	r.Header.Set("Authorization", "Bearer invalid-secret")
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with invalid Bearer, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAdminAPIAuthRequired(t *testing.T) {
	f := newTestFixture(t)
	w := f.request(t, "GET", "/_admin/api/pages", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d (body: %s)", w.Code, w.Body.String())
	}
}
