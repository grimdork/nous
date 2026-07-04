package handlers

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestCreateGallery(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"title":"My Gallery","slug":"my-gallery"}`
	w := f.request(t, "POST", "/_admin/api/galleries?site_id="+itos(f.siteID), body, token)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("expected 201/200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestListGalleries(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	f.request(t, "POST", "/_admin/api/galleries?site_id="+itos(f.siteID), `{"title":"G1","slug":"g1"}`, token)

	w := f.request(t, "GET", "/_admin/api/galleries?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetGallery(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	createW := f.request(t, "POST", "/_admin/api/galleries?site_id="+itos(f.siteID), `{"title":"G","slug":"g"}`, token)
	var created struct {
		Gallery struct {
			ID int64 `json:"id"`
		} `json:"gallery"`
	}
	json.Unmarshal(createW.Body.Bytes(), &created)

	w := f.request(t, "GET", "/_admin/api/galleries/"+itos(created.Gallery.ID)+"?site_id="+itos(f.siteID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpdateGallery(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	createW := f.request(t, "POST", "/_admin/api/galleries?site_id="+itos(f.siteID), `{"title":"G","slug":"g"}`, token)
	var created struct {
		Gallery struct {
			ID int64 `json:"id"`
		} `json:"gallery"`
	}
	json.Unmarshal(createW.Body.Bytes(), &created)

	body := `{"title":"Updated","description":"New desc"}`
	w := f.request(t, "PUT", "/_admin/api/galleries/"+itos(created.Gallery.ID), body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDeleteGallery(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	createW := f.request(t, "POST", "/_admin/api/galleries?site_id="+itos(f.siteID), `{"title":"G","slug":"g"}`, token)
	var created struct {
		Gallery struct {
			ID int64 `json:"id"`
		} `json:"gallery"`
	}
	json.Unmarshal(createW.Body.Bytes(), &created)

	w := f.request(t, "DELETE", "/_admin/api/galleries/"+itos(created.Gallery.ID), "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGalleryMediaAdd(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	gW := f.request(t, "POST", "/_admin/api/galleries?site_id="+itos(f.siteID), `{"title":"G","slug":"g"}`, token)
	var g struct {
		Gallery struct {
			ID int64 `json:"id"`
		} `json:"gallery"`
	}
	json.Unmarshal(gW.Body.Bytes(), &g)

	// Create media via API (requires multipart, so use DB directly)
	med, _ := f.db.CreateMedia(&models.Media{
		SiteID: f.siteID, Filename: "photo.jpg", MimeType: "image/jpeg",
		SizeBytes: 100, UploadedBy: f.userID,
	})

	body := `{"gallery_id":` + itos(g.Gallery.ID) + `,"media_id":` + itos(med.ID) + `,"sort_order":1,"caption":"A photo"}`
	w := f.request(t, "POST", "/_admin/api/gallery-media?site_id="+itos(f.siteID), body, token)
	if w.Code != http.StatusCreated && w.Code != http.StatusOK {
		t.Fatalf("expected 201/200, got %d: %s", w.Code, w.Body.String())
	}
}
