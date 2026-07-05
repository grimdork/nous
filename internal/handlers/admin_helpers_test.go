package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseID(t *testing.T) {
	w := httptest.NewRecorder()
	_, ok := parseID(w, "")
	if ok {
		t.Fatal("expected false for empty ID")
	}
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}

	w2 := httptest.NewRecorder()
	_, ok = parseID(w2, "abc")
	if ok {
		t.Fatal("expected false for invalid ID")
	}
	if w2.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w2.Code)
	}

	w3 := httptest.NewRecorder()
	id, ok := parseID(w3, "42")
	if !ok {
		t.Fatal("expected true for valid ID")
	}
	if id != 42 {
		t.Fatalf("expected 42, got %d", id)
	}
}

func TestDecodeJSON(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("Content-Type", "application/json")
	var v struct {
		Name string `json:"name"`
	}
	if decodeJSON(w, r, &v) {
		t.Fatal("expected false for nil body")
	}

	w2 := httptest.NewRecorder()
	r2 := httptest.NewRequest("POST", "/", brokenBodyReader{})
	r2.Header.Set("Content-Type", "application/json")
	if decodeJSON(w2, r2, &v) {
		t.Fatal("expected false for broken body")
	}
}

type brokenBodyReader struct{}

func (brokenBodyReader) Read([]byte) (int, error) {
	return 0, http.ErrBodyNotAllowed
}

func (brokenBodyReader) Close() error {
	return nil
}

func TestServerError(t *testing.T) {
	w := httptest.NewRecorder()
	serverError(w, http.ErrBodyNotAllowed)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestHelpersMethodNotAllowed(t *testing.T) {
	w := httptest.NewRecorder()
	methodNotAllowed(w)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", w.Code)
	}
}

func TestBadRequest(t *testing.T) {
	w := httptest.NewRecorder()
	badRequest(w, "something")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetSiteIDNoParam(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)
	r := httptest.NewRequest("GET", "/_admin/api/pages", nil)
	r.Header.Set("X-CSRF-Token", f.csrfToken)
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: f.csrfToken})
	r.AddCookie(&http.Cookie{Name: "nous_session", Value: token})
	r.Host = "test.example.com"
	siteID := f.handler.getSiteID(r)
	if siteID != f.siteID {
		t.Fatalf("expected %d, got %d", f.siteID, siteID)
	}
}

func TestGetSiteIDWithParam(t *testing.T) {
	f := newTestFixture(t)
	r := httptest.NewRequest("GET", "/_admin/api/pages?site_id="+itos(f.siteID), nil)
	siteID := f.handler.getSiteID(r)
	if siteID != f.siteID {
		t.Fatalf("expected %d, got %d", f.siteID, siteID)
	}
}
