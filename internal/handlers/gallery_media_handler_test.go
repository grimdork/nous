package handlers

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestGalleryMediaListMissingGalleryID(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/gallery-media", "", token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGalleryMediaCreateMissingIDs(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/gallery-media",
		`{"gallery_id":0,"media_id":0}`, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGalleryMediaMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "PATCH", "/_admin/api/gallery-media", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGalleryMediaCreateAndRemove(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	// Create a gallery
	w := f.request(t, "POST", "/_admin/api/galleries?site_id="+itos(f.siteID),
		`{"name":"Test Gallery","title":"Test Gallery","slug":"test-gallery"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var gal struct {
		Gallery struct {
			ID int64 `json:"id"`
		} `json:"gallery"`
	}
	json.Unmarshal(w.Body.Bytes(), &gal)

	// Create media via direct DB insert
	media, err := f.db.CreateMedia(&models.Media{
		SiteID: f.siteID, Filename: "test.jpg",
		OriginalName: "test.jpg", Path: "media/test.jpg",
		MimeType: "image/jpeg", SizeBytes: 100, UploadedBy: f.userID,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Add media to gallery
	w2 := f.request(t, "POST", "/_admin/api/gallery-media",
		`{"gallery_id":`+itos(gal.Gallery.ID)+`,"media_id":`+itos(media.ID)+`}`, token)
	if w2.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w2.Code, w2.Body.String())
	}

	// List gallery media
	w3 := f.request(t, "GET",
		"/_admin/api/gallery-media?gallery_id="+itos(gal.Gallery.ID), "", token)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w3.Code, w3.Body.String())
	}

	// Parse the created gallery-media record ID
	var gmResp struct {
		Media struct {
			ID int64 `json:"id"`
		} `json:"media"`
	}
	json.Unmarshal(w2.Body.Bytes(), &gmResp)
	if gmResp.Media.ID == 0 {
		t.Fatal("expected non-zero gallery-media ID")
	}

	// Remove media from gallery
	w4 := f.request(t, "DELETE",
		"/_admin/api/gallery-media/"+itos(gmResp.Media.ID),
		"", token)
	if w4.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w4.Code, w4.Body.String())
	}
}
