package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestCreateNavbar(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"name":"Main Nav","page_type_filter":"page,post"}`
	w := f.request(t, "POST", "/_admin/api/navbars?site_id="+itos(f.siteID), body, token)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("expected 201/200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestListNavbars(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	f.request(t, "POST", "/_admin/api/navbars?site_id="+itos(f.siteID), `{"name":"Nav1"}`, token)
	f.request(t, "POST", "/_admin/api/navbars?site_id="+itos(f.siteID), `{"name":"Nav2"}`, token)

	w := f.request(t, "GET", "/_admin/api/navbars?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Navbars []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"navbars"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Navbars) != 2 {
		t.Fatalf("expected 2 navbars, got %d", len(resp.Navbars))
	}
}

func TestUpdateNavbar(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	createW := f.request(t, "POST", "/_admin/api/navbars?site_id="+itos(f.siteID), `{"name":"Old"}`, token)
	var created struct {
		Navbar struct {
			ID int64 `json:"id"`
		} `json:"navbar"`
	}
	json.Unmarshal(createW.Body.Bytes(), &created)

	body := `{"name":"New","page_type_filter":"post"}`
	w := f.request(t, "PUT", "/_admin/api/navbars/"+itos(created.Navbar.ID), body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDeleteNavbar(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	createW := f.request(t, "POST", "/_admin/api/navbars?site_id="+itos(f.siteID), `{"name":"To Delete"}`, token)
	var created struct {
		Navbar struct {
			ID int64 `json:"id"`
		} `json:"navbar"`
	}
	json.Unmarshal(createW.Body.Bytes(), &created)

	w := f.request(t, "DELETE", "/_admin/api/navbars/"+itos(created.Navbar.ID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestNavbarGetByIDNotFound(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/navbars/99999", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestNavbarsMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "TRACE", "/_admin/api/navbars", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateNavbarItem(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	navW := f.request(t, "POST", "/_admin/api/navbars?site_id="+itos(f.siteID), `{"name":"Nav"}`, token)
	var nav struct {
		Navbar struct {
			ID int64 `json:"id"`
		} `json:"navbar"`
	}
	json.Unmarshal(navW.Body.Bytes(), &nav)

	body := `{"navbar_id":` + itos(nav.Navbar.ID) + `,"label":"Home","url":"/","sort_order":1}`
	w := f.request(t, "POST", "/_admin/api/navbar-items?site_id="+itos(f.siteID), body, token)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("expected 201/200, got %d: %s", w.Code, w.Body.String())
	}
}
