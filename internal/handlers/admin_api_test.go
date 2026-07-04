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
