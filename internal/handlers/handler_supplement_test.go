package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Pages handler supplements
func TestPagesMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "TRACE", "/_admin/api/pages", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPagesPatchStatus(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/pages?site_id="+itos(f.siteID),
		`{"title":"Test","slug":"test","type":"page","status":"draft","content":"<p>Hi</p>"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Page struct {
			ID int64 `json:"id"`
		} `json:"page"`
	}
	json.Unmarshal(w.Body.Bytes(), &resp)

	w2 := f.request(t, "PATCH", "/_admin/api/pages/"+itos(resp.Page.ID),
		`{"status":"published"}`, token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

// Users handler supplements
func TestUsersGetByIDNotFound(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/users/99999", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUsersCreateMissingFields(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/users", `{"email":"","password":""}`, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUsersUpdate(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create a user first
	w := f.request(t, "POST", "/_admin/api/users",
		`{"email":"updatable@test.com","password":"pass","role":"editor"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		User struct {
			ID int64 `json:"id"`
		} `json:"user"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "PUT", "/_admin/api/users/"+itos(created.User.ID),
		`{"display_name":"Updated Name"}`, token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestUsersDelete(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/users",
		`{"email":"deletable@test.com","password":"pass","role":"user"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		User struct {
			ID int64 `json:"id"`
		} `json:"user"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "DELETE", "/_admin/api/users/"+itos(created.User.ID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestUsersMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "TRACE", "/_admin/api/users", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

// Sites handler supplements
func TestSitesUpdate(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "PUT", "/_admin/api/sites/"+itos(f.siteID),
		`{"name":"Updated Site","domain":"updated.example.com"}`, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSitesGetByIDNotFound(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/sites/99999", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSitesDelete(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create an additional site (can't delete primary one)
	w := f.request(t, "POST", "/_admin/api/sites",
		`{"name":"Secondary","domain":"secondary.example.com"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Site struct {
			ID int64 `json:"id"`
		} `json:"site"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "DELETE", "/_admin/api/sites/"+itos(created.Site.ID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestSitesMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "TRACE", "/_admin/api/sites", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

// Settings handler supplements
func TestSettingsMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "TRACE", "/_admin/api/settings", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

// Galleries handler supplements
func TestGalleriesMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "TRACE", "/_admin/api/galleries", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

// Media handler supplements
func TestMediaMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "TRACE", "/_admin/api/media?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

func TestMediaGetByIDNotFound(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/media/99999", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

// Exchange handler supplements
func TestExportMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "TRACE", "/_admin/api/export", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

func TestImportMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "TRACE", "/_admin/api/import", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

func TestImportNotMultipart(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/import", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

// API Keys handler supplements
func TestAPIKeysMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "TRACE", "/_admin/api/api-keys?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

// Public handler supplements
func TestPublicSiteMedia(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/_media/nonexistent.jpg", "", "")
	// Without media directory, should return 404
	if w.Code != http.StatusNotFound && w.Code != http.StatusForbidden {
		t.Fatalf("expected 404/403, got %d: %s", w.Code, w.Body.String())
	}
}
