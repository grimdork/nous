package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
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

func TestReplaceMedia(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	mediaDir := filepath.Join(f.cfg.DataDir, "sites", fmt.Sprint(f.siteID), "media")
	if err := os.MkdirAll(mediaDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create an existing file on disk
	oldFile := filepath.Join(mediaDir, "oldphoto.jpg")
	if err := os.WriteFile(oldFile, []byte("olddata"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create the DB record for existing media
	oldMedia, err := f.db.CreateMedia(&models.Media{
		SiteID: f.siteID, Filename: "oldphoto.jpg", MimeType: "image/jpeg",
		Path: "media/oldphoto.jpg", SizeBytes: 7, UploadedBy: f.userID,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Send PUT with a new file to replace the old media
	var buf bytes.Buffer
	mp := multipart.NewWriter(&buf)
	fw, _ := mp.CreateFormFile("file", "newphoto.jpg")
	io.WriteString(fw, "newimagedata")
	mp.Close()

	r := httptest.NewRequest("PUT", "/_admin/api/media/"+itos(oldMedia.ID)+"?site_id="+itos(f.siteID), &buf)
	r.Header.Set("Content-Type", mp.FormDataContentType())
	r.Header.Set("X-CSRF-Token", f.csrfToken)
	r.AddCookie(&http.Cookie{Name: "nous_session", Value: token})
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: f.csrfToken})
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Media *models.Media `json:"media"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Media.ID != oldMedia.ID {
		t.Fatalf("expected media ID %d, got %d", oldMedia.ID, resp.Media.ID)
	}
}

func TestReplaceMediaNotFound(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	var buf bytes.Buffer
	mp := multipart.NewWriter(&buf)
	fw, _ := mp.CreateFormFile("file", "photo.jpg")
	io.WriteString(fw, "data")
	mp.Close()

	r := httptest.NewRequest("PUT", "/_admin/api/media/99999?site_id="+itos(f.siteID), &buf)
	r.Header.Set("Content-Type", mp.FormDataContentType())
	r.Header.Set("X-CSRF-Token", f.csrfToken)
	r.AddCookie(&http.Cookie{Name: "nous_session", Value: token})
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: f.csrfToken})
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUploadMediaWithRealImage(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create a valid JPEG image
	img := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	var imgBuf bytes.Buffer
	if err := jpeg.Encode(&imgBuf, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	mp := multipart.NewWriter(&buf)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="file"; filename="testimage.jpg"`)
	h.Set("Content-Type", "image/jpeg")
	fw, _ := mp.CreatePart(h)
	fw.Write(imgBuf.Bytes())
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

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Media []*models.Media `json:"media"`
		Count int             `json:"count"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Count != 1 || len(resp.Media) != 1 {
		t.Fatalf("expected 1 media item, got count=%d len=%d", resp.Count, len(resp.Media))
	}
	m := resp.Media[0]
	if m.Width != 100 || m.Height != 100 {
		t.Fatalf("expected 100x100, got %dx%d", m.Width, m.Height)
	}
	if m.ThumbnailPath == "" {
		t.Fatal("expected thumbnail path to be set")
	}
	// Verify thumbnail file exists on disk
	thumbFullPath := filepath.Join(f.cfg.DataDir, "sites", fmt.Sprint(f.siteID), m.ThumbnailPath)
	if _, err := os.Stat(thumbFullPath); os.IsNotExist(err) {
		t.Fatalf("thumbnail file not found: %s", thumbFullPath)
	}
}

func TestUploadMediaWithFolderID(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	folder, err := f.db.CreateMediaFolder(f.siteID, "Photos", nil)
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	mp := multipart.NewWriter(&buf)
	fw, _ := mp.CreateFormFile("file", "photo.jpg")
	io.WriteString(fw, "imagedata")
	mp.Close()

	url := fmt.Sprintf("/_admin/api/media?site_id=%d&folder_id=%d", f.siteID, folder.ID)
	r := httptest.NewRequest("POST", url, &buf)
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

	// Verify folder was assigned
	var resp struct {
		Media []*models.Media `json:"media"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Media) != 1 {
		t.Fatalf("expected 1 media, got %d", len(resp.Media))
	}
	if resp.Media[0].FolderID == nil || *resp.Media[0].FolderID != folder.ID {
		t.Fatal("expected folder_id to be assigned")
	}
}

func TestGetMediaNonNumericID(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/media/abc?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestRegenerateThumbnailsWithRealImage(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create a valid JPEG on disk
	img := image.NewNRGBA(image.Rect(0, 0, 50, 50))
	var imgBuf bytes.Buffer
	if err := jpeg.Encode(&imgBuf, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}
	mediaDir := filepath.Join(f.cfg.DataDir, "sites", fmt.Sprint(f.siteID), "media")
	if err := os.MkdirAll(mediaDir, 0755); err != nil {
		t.Fatal(err)
	}
	imgPath := filepath.Join(mediaDir, "toregen.jpg")
	if err := os.WriteFile(imgPath, imgBuf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}

	// Create a DB record with no thumbnail (simulating migration import or failed processing)
	med, err := f.db.CreateMedia(&models.Media{
		SiteID:     f.siteID,
		Filename:   "toregen.jpg",
		MimeType:   "image/jpeg",
		Path:       "media/toregen.jpg",
		SizeBytes:  int64(len(imgBuf.Bytes())),
		UploadedBy: f.userID,
	})
	if err != nil {
		t.Fatal(err)
	}

	w := f.request(t, "POST", "/_admin/api/media/regenerate?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Results []map[string]any `json:"results"`
		Total   int              `json:"total"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Total != 1 {
		t.Fatalf("expected total 1, got %d", resp.Total)
	}
	if len(resp.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(resp.Results))
	}
	r := resp.Results[0]
	if status, ok := r["status"]; ok {
		if status != "ok" {
			t.Fatalf("expected ok status, got %v", status)
		}
	} else if errStr, ok := r["error"]; ok {
		t.Fatalf("expected success, got error: %v", errStr)
	} else {
		t.Fatalf("unexpected result format: %v", r)
	}

	// Verify DB was updated
	updated, err := f.db.GetMedia(med.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ThumbnailPath == "" {
		t.Fatal("expected thumbnail path to be set after regeneration")
	}
	if updated.Width != 50 || updated.Height != 50 {
		t.Fatalf("expected 50x50, got %dx%d", updated.Width, updated.Height)
	}

	// Verify thumbnail file exists on disk
	thumbFullPath := filepath.Join(f.cfg.DataDir, "sites", fmt.Sprint(f.siteID), updated.ThumbnailPath)
	if _, err := os.Stat(thumbFullPath); os.IsNotExist(err) {
		t.Fatalf("thumbnail file not found: %s", thumbFullPath)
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
