package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestCategoriesGetByID(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/categories?site_id="+itos(f.siteID),
		`{"name":"News","slug":"news"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Category struct {
			ID int64 `json:"id"`
		} `json:"category"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "GET", "/_admin/api/categories/"+itos(created.Category.ID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestCategoriesGetByIDNotFound(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/categories/99999", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCategoriesUpdate(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/categories?site_id="+itos(f.siteID),
		`{"name":"News","slug":"news"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Category struct {
			ID int64 `json:"id"`
		} `json:"category"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "PUT", "/_admin/api/categories/"+itos(created.Category.ID),
		`{"name":"Updated","slug":"updated"}`, token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestCategoriesReorderSortOrder(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/categories?site_id="+itos(f.siteID),
		`{"name":"News","slug":"news"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Category struct {
			ID int64 `json:"id"`
		} `json:"category"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "PATCH", "/_admin/api/categories/"+itos(created.Category.ID),
		`{"sort_order":5}`, token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestCategoriesDelete(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/categories?site_id="+itos(f.siteID),
		`{"name":"DeleteMe","slug":"deleteme"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Category struct {
			ID int64 `json:"id"`
		} `json:"category"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "DELETE", "/_admin/api/categories/"+itos(created.Category.ID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestCategoriesMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "TRACE", "/_admin/api/categories", ``, token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}
