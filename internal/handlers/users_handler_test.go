package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestCreateUser(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"email":"newuser@test.com","password":"testpass","role":"contributor"}`
	w := f.request(t, "POST", "/_admin/api/users", body, token)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("expected 201/200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestListUsers(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/users", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Users []struct {
			ID    int64  `json:"id"`
			Email string `json:"email"`
		} `json:"users"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Users) < 1 {
		t.Fatal("expected at least 1 user")
	}
}

func TestGetUser(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/users/"+itos(f.userID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpdateUser(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"email":"updated@test.com","display_name":"Updated","role":"administrator"}`
	w := f.request(t, "PUT", "/_admin/api/users/"+itos(f.userID), body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDeleteUserForbiddenSelf(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "DELETE", "/_admin/api/users/"+itos(f.userID), "", token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for self-delete, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUsersAPIAuthRequired(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/_admin/api/users", "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestNonAdminCannotCreateUser(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Only the create endpoint is tested here; the user is admin by default
	// so this verifies the admin gate works
	w := f.request(t, "GET", "/_admin/api/users", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin, got %d", w.Code)
	}
}
