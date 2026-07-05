package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestCategoryCRUDAPI(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"name":"Tech","slug":"tech"}`
	w := f.request(t, "POST", "/_admin/api/categories?site_id="+itos(f.siteID), body, token)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("expected 201/200, got %d: %s", w.Code, w.Body.String())
	}

	w2 := f.request(t, "GET", "/_admin/api/categories?site_id="+itos(f.siteID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
	var resp struct {
		Categories []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"categories"`
	}
	json.Unmarshal(w2.Body.Bytes(), &resp)
	if len(resp.Categories) == 0 {
		t.Fatal("expected at least one category")
	}
}

func TestTagCRUDAPI(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"name":"Golang","slug":"golang"}`
	w := f.request(t, "POST", "/_admin/api/tags?site_id="+itos(f.siteID), body, token)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("expected 201/200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSettingsAPI(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"site_name":"My Site","site_description":"A test site"}`
	w := f.request(t, "POST", "/_admin/api/settings?site_id="+itos(f.siteID), body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	w2 := f.request(t, "GET", "/_admin/api/settings?site_id="+itos(f.siteID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
	if !strings.Contains(w2.Body.String(), "My Site") {
		t.Fatalf("expected My Site in settings, got: %s", w2.Body.String())
	}
}

func TestPublishAPI(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/publish?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUsersCRUD(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"email":"newuser@test.com","password":"password123","role":"editor"}`
	w := f.request(t, "POST", "/_admin/api/users", body, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("creating user: %d: %s", w.Code, w.Body.String())
	}

	w2 := f.request(t, "GET", "/_admin/api/users", "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("listing users: %d: %s", w2.Code, w2.Body.String())
	}
}

func TestUserDeleteSelf(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "DELETE", "/_admin/api/users/"+itos(f.userID), "", token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when deleting self, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUserNonAdminCreate(t *testing.T) {
	f := newTestFixture(t)
	editor, err := f.db.CreateUser("editor@test.com", "hash", "Editor", "editor")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := f.sessions.Create(editor.ID, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}

	w := f.request(t, "POST", "/_admin/api/users", `{"email":"u@t.com","password":"p"}`, sess.Token)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin, got %d: %s", w.Code, w.Body.String())
	}
}

func TestNavbarsCRUD(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"name":"Main"}`
	w := f.request(t, "POST", "/_admin/api/navbars?site_id="+itos(f.siteID), body, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("creating navbar: %d: %s", w.Code, w.Body.String())
	}

	var created struct {
		Navbar struct {
			ID int64 `json:"id"`
		} `json:"navbar"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	w2 := f.request(t, "GET", "/_admin/api/navbars?site_id="+itos(f.siteID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("listing navbars: %d: %s", w2.Code, w2.Body.String())
	}

	update := `{"name":"Updated"}`
	w3 := f.request(t, "PUT", "/_admin/api/navbars/"+itos(created.Navbar.ID), update, token)
	if w3.Code != http.StatusOK {
		t.Fatalf("updating navbar: %d: %s", w3.Code, w3.Body.String())
	}

	w4 := f.request(t, "DELETE", "/_admin/api/navbars/"+itos(created.Navbar.ID), "", token)
	if w4.Code != http.StatusOK {
		t.Fatalf("deleting navbar: %d: %s", w4.Code, w4.Body.String())
	}
}

func TestNavbarItemsCRUD(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	nav, err := f.db.CreateNavbar("Test Nav", f.siteID, "")
	if err != nil {
		t.Fatal(err)
	}

	body := `{"navbar_id":` + itos(nav.ID) + `,"label":"Home","url":"/","type":"link"}`
	w := f.request(t, "POST", "/_admin/api/navbar-items?site_id="+itos(f.siteID), body, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("creating navbar item: %d: %s", w.Code, w.Body.String())
	}

	var created struct {
		Item struct {
			ID int64 `json:"id"`
		} `json:"item"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	w2 := f.request(t, "GET", "/_admin/api/navbar-items?navbar_id="+itos(nav.ID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("listing navbar items: %d: %s", w2.Code, w2.Body.String())
	}

	w3 := f.request(t, "DELETE", "/_admin/api/navbar-items/"+itos(created.Item.ID), "", token)
	if w3.Code != http.StatusOK {
		t.Fatalf("deleting navbar item: %d: %s", w3.Code, w3.Body.String())
	}
}

func TestGalleriesCRUD(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"title":"Photo Gallery","slug":"photos","description":"My photos"}`
	w := f.request(t, "POST", "/_admin/api/galleries?site_id="+itos(f.siteID), body, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("creating gallery: %d: %s", w.Code, w.Body.String())
	}

	w2 := f.request(t, "GET", "/_admin/api/galleries?site_id="+itos(f.siteID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("listing galleries: %d: %s", w2.Code, w2.Body.String())
	}
}

func TestSiteCreateAndGetByID(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"name":"New Site","domain":"newsite.example.com"}`
	w := f.request(t, "POST", "/_admin/api/sites", body, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("creating site: %d: %s", w.Code, w.Body.String())
	}

	var created struct {
		Site struct {
			ID     int64  `json:"id"`
			Name   string `json:"name"`
			Domain string `json:"domain"`
		} `json:"site"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Site.Name != "New Site" {
		t.Fatalf("expected 'New Site', got %q", created.Site.Name)
	}

	w2 := f.request(t, "GET", "/_admin/api/sites/"+itos(created.Site.ID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("getting site by ID: %d: %s", w2.Code, w2.Body.String())
	}
}

func TestSiteUpdate(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"name":"Updated Site","domain":"updated.example.com","theme":"core"}`
	w := f.request(t, "PUT", "/_admin/api/sites/"+itos(f.siteID), body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("updating site: %d: %s", w.Code, w.Body.String())
	}
}

func TestSiteDelete(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	site, err := f.db.CreateSite("Delete Me", "delete.example.com", f.userID)
	if err != nil {
		t.Fatal(err)
	}

	w := f.request(t, "DELETE", "/_admin/api/sites/"+itos(site.ID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("deleting site: %d: %s", w.Code, w.Body.String())
	}
}

func TestSitesAPI(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/sites", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Sites []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"sites"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Sites) == 0 {
		t.Fatal("expected at least one site")
	}
}
