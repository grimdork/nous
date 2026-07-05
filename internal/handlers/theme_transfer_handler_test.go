package handlers

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestThemeExportMissingName(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/themes/export", "", token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestThemeImportCorruptZip(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	var body bytes.Buffer
	mp := multipart.NewWriter(&body)
	fw, _ := mp.CreateFormFile("file", "corrupt.zip")
	fw.Write([]byte("not-a-zip-file"))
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

func TestThemeImportInvalidThemeJSON(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// ZIP with theme.json containing empty name
	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	fw, _ := zw.Create("theme.json")
	fw.Write([]byte(`{"name":""}`))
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

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestThemeImportMalformedJSON(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	fw, _ := zw.Create("theme.json")
	fw.Write([]byte(`{invalid json}`))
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

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestThemeImportMissingThemeJSON(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	fw, _ := zw.Create("random.css")
	fw.Write([]byte("body {}"))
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

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestThemeImportPathTraversal(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	fw, _ := zw.Create("theme.json")
	fw.Write([]byte(`{"name":"safe-theme"}`))
	// Attempt path traversal entry
	fw2, _ := zw.Create("../../../etc/passwd")
	fw2.Write([]byte("root:x:0:0:"))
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

	// Verify the safe theme was created but the traversal file was not
	themeDir := filepath.Join(f.cfg.DataDir, "themes", "safe-theme")
	if _, err := os.Stat(filepath.Join(themeDir, "theme.json")); os.IsNotExist(err) {
		t.Fatal("expected theme.json to exist")
	}
	if _, err := os.Stat(filepath.Join(themeDir, "../../../etc/passwd")); err == nil {
		t.Fatal("path traversal file should not have been written")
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
