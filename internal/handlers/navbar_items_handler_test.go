package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestNavbarItemsListMissingNavbarID(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/navbar-items", "", token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestNavbarItemsCreate(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create a navbar first
	w := f.request(t, "POST", "/_admin/api/navbars?site_id="+itos(f.siteID),
		`{"name":"Main"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var nb struct {
		Navbar struct {
			ID int64 `json:"id"`
		} `json:"navbar"`
	}
	json.Unmarshal(w.Body.Bytes(), &nb)

	body := `{"navbar_id":` + itos(nb.Navbar.ID) + `,"label":"Home","url":"/"}`
	w2 := f.request(t, "POST", "/_admin/api/navbar-items", body, token)
	if w2.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestNavbarItemsCreateMissingLabel(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/navbar-items",
		`{"navbar_id":1,"label":"","url":"/"}`, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestNavbarItemsGetByID(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/navbars?site_id="+itos(f.siteID),
		`{"name":"Main"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var nb struct {
		Navbar struct {
			ID int64 `json:"id"`
		} `json:"navbar"`
	}
	json.Unmarshal(w.Body.Bytes(), &nb)

	body := `{"navbar_id":` + itos(nb.Navbar.ID) + `,"label":"Home","url":"/"}`
	w2 := f.request(t, "POST", "/_admin/api/navbar-items", body, token)
	if w2.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w2.Code, w2.Body.String())
	}
	var item struct {
		Item struct {
			ID int64 `json:"id"`
		} `json:"item"`
	}
	json.Unmarshal(w2.Body.Bytes(), &item)

	w3 := f.request(t, "GET", "/_admin/api/navbar-items/"+itos(item.Item.ID), "", token)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w3.Code, w3.Body.String())
	}
}

func TestNavbarItemsGetByIDNotFound(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/navbar-items/99999", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestNavbarItemsUpdate(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/navbars?site_id="+itos(f.siteID),
		`{"name":"Main"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var nb struct {
		Navbar struct {
			ID int64 `json:"id"`
		} `json:"navbar"`
	}
	json.Unmarshal(w.Body.Bytes(), &nb)

	body := `{"navbar_id":` + itos(nb.Navbar.ID) + `,"label":"Home","url":"/"}`
	w2 := f.request(t, "POST", "/_admin/api/navbar-items", body, token)
	if w2.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w2.Code, w2.Body.String())
	}
	var item struct {
		Item struct {
			ID int64 `json:"id"`
		} `json:"item"`
	}
	json.Unmarshal(w2.Body.Bytes(), &item)

	w3 := f.request(t, "PUT", "/_admin/api/navbar-items/"+itos(item.Item.ID),
		`{"label":"About","url":"/about"}`, token)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w3.Code, w3.Body.String())
	}
}

func TestNavbarItemsDelete(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/navbars?site_id="+itos(f.siteID),
		`{"name":"Main"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var nb struct {
		Navbar struct {
			ID int64 `json:"id"`
		} `json:"navbar"`
	}
	json.Unmarshal(w.Body.Bytes(), &nb)

	body := `{"navbar_id":` + itos(nb.Navbar.ID) + `,"label":"Home","url":"/"}`
	w2 := f.request(t, "POST", "/_admin/api/navbar-items", body, token)
	if w2.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w2.Code, w2.Body.String())
	}
	var item struct {
		Item struct {
			ID int64 `json:"id"`
		} `json:"item"`
	}
	json.Unmarshal(w2.Body.Bytes(), &item)

	w3 := f.request(t, "DELETE", "/_admin/api/navbar-items/"+itos(item.Item.ID), "", token)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w3.Code, w3.Body.String())
	}
}

func TestNavbarItemsMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "PATCH", "/_admin/api/navbar-items", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}
