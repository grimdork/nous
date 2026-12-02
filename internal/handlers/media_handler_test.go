package handlers

import (
	"encoding/json"
	"net/http"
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

func TestGetMediaNonNumericID(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/media/abc?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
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
