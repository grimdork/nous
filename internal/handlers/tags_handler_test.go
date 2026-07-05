package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestTagsGetByID(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/tags?site_id="+itos(f.siteID),
		`{"name":"Golang"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Tag struct {
			ID int64 `json:"id"`
		} `json:"tag"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "GET", "/_admin/api/tags/"+itos(created.Tag.ID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestTagsGetByIDNotFound(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/tags/99999", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestTagsCreateAutoSlug(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/tags?site_id="+itos(f.siteID),
		`{"name":"My New Tag"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Tag struct {
			Slug string `json:"slug"`
		} `json:"tag"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)
	if created.Tag.Slug != "my-new-tag" {
		t.Fatalf("expected 'my-new-tag', got %q", created.Tag.Slug)
	}
}

func TestTagsUpdate(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/tags?site_id="+itos(f.siteID),
		`{"name":"Golang"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Tag struct {
			ID int64 `json:"id"`
		} `json:"tag"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "PUT", "/_admin/api/tags/"+itos(created.Tag.ID),
		`{"name":"Updated","slug":"updated"}`, token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestTagsUpdateAutoSlug(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/tags?site_id="+itos(f.siteID),
		`{"name":"Golang","slug":"golang"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Tag struct {
			ID int64 `json:"id"`
		} `json:"tag"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "PUT", "/_admin/api/tags/"+itos(created.Tag.ID),
		`{"name":"Updated Name"}`, token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestTagsDelete(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/tags?site_id="+itos(f.siteID),
		`{"name":"DeleteMe"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Tag struct {
			ID int64 `json:"id"`
		} `json:"tag"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "DELETE", "/_admin/api/tags/"+itos(created.Tag.ID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestTagsMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "PATCH", "/_admin/api/tags", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}
