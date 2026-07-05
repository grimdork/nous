package handlers

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestThemeImport(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	fw, _ := zw.Create("theme.json")
	fw.Write([]byte(`{"name":"imported-theme","title":"Imported"}`))
	fw2, _ := zw.Create("theme.css")
	fw2.Write([]byte("body { color: red; }"))
	zw.Close()

	var body bytes.Buffer
	mp := multipart.NewWriter(&body)
	fw3, _ := mp.CreateFormFile("file", "theme.zip")
	io.Copy(fw3, &zipBuf)
	mp.Close()

	r := httptest.NewRequest("POST", "/_admin/api/themes/import", &body)
	r.Header.Set("Content-Type", mp.FormDataContentType())
	r.Header.Set("X-CSRF-Token", f.csrfToken)
	r.AddCookie(&http.Cookie{Name: "nous_session", Value: token})
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: f.csrfToken})
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Theme struct {
			Name  string `json:"name"`
			Title string `json:"title"`
		} `json:"theme"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Theme.Name != "imported-theme" {
		t.Fatalf("expected 'imported-theme', got %q", resp.Theme.Name)
	}
}

func TestThemeImportDuplicate(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)
	createTheme(t, f, token, "existing-theme")

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	fw, _ := zw.Create("theme.json")
	fw.Write([]byte(`{"name":"existing-theme"}`))
	zw.Close()

	var body bytes.Buffer
	mp := multipart.NewWriter(&body)
	fw2, _ := mp.CreateFormFile("file", "theme.zip")
	io.Copy(fw2, &zipBuf)
	mp.Close()

	r := httptest.NewRequest("POST", "/_admin/api/themes/import", &body)
	r.Header.Set("Content-Type", mp.FormDataContentType())
	r.Header.Set("X-CSRF-Token", f.csrfToken)
	r.AddCookie(&http.Cookie{Name: "nous_session", Value: token})
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: f.csrfToken})
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", w.Code, w.Body.String())
	}
}

func TestThemeImportNoFile(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	var body bytes.Buffer
	mp := multipart.NewWriter(&body)
	mp.Close()

	r := httptest.NewRequest("POST", "/_admin/api/themes/import", &body)
	r.Header.Set("Content-Type", mp.FormDataContentType())
	r.Header.Set("X-CSRF-Token", f.csrfToken)
	r.AddCookie(&http.Cookie{Name: "nous_session", Value: token})
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: f.csrfToken})
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}
