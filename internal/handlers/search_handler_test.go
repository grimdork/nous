package handlers

import (
	"net/http"
	"strings"
	"testing"
)

func TestSearchMissingQuery(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", 	"/_search", "", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSearchWithResults(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create a published page with searchable content
	w := f.request(t, "POST", "/_admin/api/pages?site_id="+itos(f.siteID),
		`{"title":"Find Me","slug":"find-me","type":"page","status":"published","content":"<p>This is searchable content</p>"}`,
		token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	w2 := f.request(t, "GET", "/_search?q=searchable", "", "")
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
	if !strings.Contains(w2.Body.String(), "Find Me") {
		t.Fatalf("expected search results, got: %s", w2.Body.String())
	}
}

func TestSearchNoResults(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "GET", "/_search?q=nonexistent", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "No results found") {
		t.Fatalf("expected no-results message, got: %s", w.Body.String())
	}
}

func TestPostsList(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create a published post
	f.request(t, "POST", "/_admin/api/pages?site_id="+itos(f.siteID),
		`{"title":"Post One","slug":"post-one","type":"post","status":"published","content":"<p>Content</p>"}`,
		token)

	w := f.request(t, "GET", 	"/_posts", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Post One") {
		t.Fatalf("expected post title, got: %s", w.Body.String())
	}
}

func TestPostsListWithCategory(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create category and post
	w := f.request(t, "POST", "/_admin/api/categories?site_id="+itos(f.siteID),
		`{"name":"Tech","slug":"tech"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	w2 := f.request(t, "GET", "/_posts?category=tech", "", "")
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}
