package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestListMedia(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/media?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetMedia(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	med, _ := f.db.CreateMedia(&models.Media{
		SiteID: f.siteID, Filename: "test.jpg", MimeType: "image/jpeg",
		SizeBytes: 100, UploadedBy: f.userID,
	})

	w := f.request(t, "GET", "/_admin/api/media/"+itos(med.ID)+"?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPatchMedia(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	med, _ := f.db.CreateMedia(&models.Media{
		SiteID: f.siteID, Filename: "test.jpg", MimeType: "image/jpeg",
		SizeBytes: 100, UploadedBy: f.userID,
	})

	body := `{"original_name":"Updated Photo","alt_text":"New alt"}`
	w := f.request(t, "PATCH", "/_admin/api/media/"+itos(med.ID), body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDeleteMedia(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	med, _ := f.db.CreateMedia(&models.Media{
		SiteID: f.siteID, Filename: "todelete.jpg", MimeType: "image/jpeg",
		SizeBytes: 100, UploadedBy: f.userID,
	})

	w := f.request(t, "DELETE", "/_admin/api/media/"+itos(med.ID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUploadMedia(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	var buf bytes.Buffer
	mp := multipart.NewWriter(&buf)
	fw, _ := mp.CreateFormFile("file", "photo.jpg")
	io.WriteString(fw, "fakeimagedata")
	mp.Close()

	r := httptest.NewRequest("POST", "/_admin/api/media?site_id="+itos(f.siteID), &buf)
	r.Header.Set("Content-Type", mp.FormDataContentType())
	r.Header.Set("X-CSRF-Token", f.csrfToken)
	r.AddCookie(&http.Cookie{Name: "nous_session", Value: token})
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: f.csrfToken})
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)

	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("expected 201/200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUploadMediaWithoutFile(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	var buf bytes.Buffer
	mp := multipart.NewWriter(&buf)
	mp.Close()

	r := httptest.NewRequest("POST", "/_admin/api/media?site_id="+itos(f.siteID), &buf)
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

func TestRegenerateThumbnails(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/media/regenerate?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total":0`) {
		t.Fatalf("expected total:0, got %s", w.Body.String())
	}
}

func TestRegenerateThumbnailsNonAdmin(t *testing.T) {
	f := newTestFixture(t)
	editor, err := f.db.CreateUser("editor@test.com", "hash", "Editor", "editor")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := f.sessions.Create(editor.ID, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}

	w := f.request(t, "POST", "/_admin/api/media/regenerate?site_id="+itos(f.siteID), "", sess.Token)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", w.Code, w.Body.String())
	}
}

func TestMediaFoldersList(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	f.db.CreateMediaFolder(f.siteID, "Photos", nil)

	w := f.request(t, "GET", "/_admin/api/folders?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Folders []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"folders"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Folders) < 1 {
		t.Fatal("expected at least 1 folder")
	}
}
