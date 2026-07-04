package handlers

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExportSite(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/export?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w.Body.Len() == 0 {
		t.Fatal("expected non-empty export body")
	}
}

func TestExportSiteUnauthenticated(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "POST", "/_admin/api/export?site_id="+itos(f.siteID), "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestImportEndpoint(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	var buf bytes.Buffer
	mp := multipart.NewWriter(&buf)
	fw, _ := mp.CreateFormFile("file", "export.json")
	io.WriteString(fw, `{"pages":[],"categories":[],"navbars":[],"sidebars":[],"settings":{}}`)
	mp.Close()

	r := httptest.NewRequest("POST", "/_admin/api/import?site_id="+itos(f.siteID), &buf)
	r.Header.Set("Content-Type", mp.FormDataContentType())
	r.Header.Set("X-CSRF-Token", f.csrfToken)
	r.AddCookie(&http.Cookie{Name: "nous_session", Value: token})
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: f.csrfToken})
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d: %s", w.Code, w.Body.String())
	}
}

func TestImportEndpointUnauthenticated(t *testing.T) {
	f := newTestFixture(t)

	w := f.request(t, "POST", "/_admin/api/import?site_id="+itos(f.siteID), "", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}
