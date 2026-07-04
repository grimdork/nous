package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestListPagesEmpty(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)
	w := f.request(t, "GET", "/_admin/api/pages?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
}

func TestCreateAndListPages(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	pageBody := `{"title":"Test Page","slug":"test-page","type":"page","content":"<p>Hello</p>","status":"draft"}`
	w := f.request(t, "POST", "/_admin/api/pages?site_id="+itos(f.siteID), pageBody, token)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("expected 201/200, got %d: %s", w.Code, w.Body.String())
	}

	w2 := f.request(t, "GET", "/_admin/api/pages?site_id="+itos(f.siteID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
	var resp struct {
		Pages []struct {
			ID    int64  `json:"id"`
			Title string `json:"title"`
		} `json:"pages"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Pages) == 0 {
		t.Fatal("expected at least one page")
	}
	if resp.Pages[0].Title != "Test Page" {
		t.Fatalf("expected Test Page, got %s", resp.Pages[0].Title)
	}
}

func TestPublicSearch(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	pageBody := `{"title":"Searchable","slug":"searchable","type":"page","content":"<p>Find me</p>","status":"published"}`
	w := f.request(t, "POST", "/_admin/api/pages?site_id="+itos(f.siteID), pageBody, token)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("creating page: %d: %s", w.Code, w.Body.String())
	}

	w2 := f.request(t, "GET", "/_search?q=Find", "", "")
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w2.Code)
	}
	if !strings.Contains(w2.Body.String(), "Searchable") {
		t.Fatalf("expected Searchable in results, got: %s", w2.Body.String())
	}
}

func TestPublicPosts(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	pageBody := `{"title":"Blog Post","slug":"blog-post","type":"post","content":"<p>Content</p>","status":"published"}`
	w := f.request(t, "POST", "/_admin/api/pages?site_id="+itos(f.siteID), pageBody, token)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("creating page: %d: %s", w.Code, w.Body.String())
	}

	w2 := f.request(t, "GET", "/_posts", "", "")
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w2.Code)
	}
	if !strings.Contains(w2.Body.String(), "Blog Post") {
		t.Fatalf("expected Blog Post in feed, got: %s", w2.Body.String())
	}
}
