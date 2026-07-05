package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestMediaFoldersCreate(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", 	"/_admin/api/folders?site_id="+itos(f.siteID),
		`{"name":"Test Folder"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestMediaFoldersCreateMissingName(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", 	"/_admin/api/folders?site_id="+itos(f.siteID),
		`{"name":""}`, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestMediaFoldersUpdate(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", 	"/_admin/api/folders?site_id="+itos(f.siteID),
		`{"name":"Test Folder"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Folder struct {
			ID int64 `json:"id"`
		} `json:"folder"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "PUT", 	"/_admin/api/folders/"+itos(created.Folder.ID),
		`{"name":"Renamed"}`, token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestMediaFoldersUpdateMissingName(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)
	siteID := f.siteID

	// Create a folder first
	w := f.request(t, "POST", 	"/_admin/api/folders?site_id="+itos(siteID),
		`{"name":"Temp"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Folder struct {
			ID int64 `json:"id"`
		} `json:"folder"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "PUT", 	"/_admin/api/folders/"+itos(created.Folder.ID),
		`{"name":""}`, token)
	if w2.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestMediaFoldersDelete(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", 	"/_admin/api/folders?site_id="+itos(f.siteID),
		`{"name":"DeleteMe"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		Folder struct {
			ID int64 `json:"id"`
		} `json:"folder"`
	}
	json.Unmarshal(w.Body.Bytes(), &created)

	w2 := f.request(t, "DELETE", 	"/_admin/api/folders/"+itos(created.Folder.ID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestMediaFoldersMethodNotAllowed(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "PATCH", 	"/_admin/api/folders", "", token)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d: %s", w.Code, w.Body.String())
	}
}
