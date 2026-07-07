package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestAPIKeyCRUD(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	body := `{"name":"Test Key"}`
	w := f.request(t, "POST", "/_admin/api/api-keys?site_id="+itos(f.siteID), body, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var createResp struct {
		Key    map[string]any `json:"key"`
		Secret string         `json:"secret"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &createResp); err != nil {
		t.Fatal(err)
	}
	if createResp.Secret == "" {
		t.Fatal("expected secret in response")
	}

	w2 := f.request(t, "GET", "/_admin/api/api-keys?site_id="+itos(f.siteID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
}

func TestAPIKeyToggle(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/api-keys?site_id="+itos(f.siteID), `{"name":"Toggle Key"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("creating key: %d: %s", w.Code, w.Body.String())
	}

	var createResp struct {
		Key struct {
			ID int64 `json:"id"`
		} `json:"key"`
	}
	json.Unmarshal(w.Body.Bytes(), &createResp)

	toggle := `{"enabled":false}`
	w2 := f.request(t, "PUT", "/_admin/api/api-keys/"+itos(createResp.Key.ID), toggle, token)
	if w2.Code != http.StatusOK {
		t.Fatalf("toggling key: %d: %s", w2.Code, w2.Body.String())
	}
}

func TestAPIKeyDelete(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/api-keys?site_id="+itos(f.siteID), `{"name":"Delete Key"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("creating key: %d: %s", w.Code, w.Body.String())
	}

	var createResp struct {
		Key struct {
			ID int64 `json:"id"`
		} `json:"key"`
	}
	json.Unmarshal(w.Body.Bytes(), &createResp)

	w2 := f.request(t, "DELETE", "/_admin/api/api-keys/"+itos(createResp.Key.ID), "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("deleting key: %d: %s", w2.Code, w2.Body.String())
	}
}

func TestAPIKeyNonEditor(t *testing.T) {
	f := newTestFixture(t)
	author, err := f.db.CreateUser("author@test.com", "hash", "Author", "author")
	if err != nil {
		t.Fatal(err)
	}

	sess, err := f.sessions.Create(author.ID, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}

	w := f.request(t, "GET", "/_admin/api/api-keys?site_id="+itos(f.siteID), "", sess.Token)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAPIKeyMissingName(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/api-keys?site_id="+itos(f.siteID), `{}`, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}
