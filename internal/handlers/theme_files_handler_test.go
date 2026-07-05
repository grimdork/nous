package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func createTheme(t *testing.T, f *testFixture, token, name string) {
	t.Helper()
	w := f.request(t, "POST", "/_admin/api/themes", `{"name":"`+name+`"}`, token)
	if w.Code != http.StatusCreated {
		t.Fatalf("creating theme %q: %d: %s", name, w.Code, w.Body.String())
	}
}

func TestThemeFilesList(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)
	createTheme(t, f, token, "list-test")

	w := f.request(t, "GET", "/_admin/api/themes/files?name=list-test", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Files []string `json:"files"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Files) == 0 {
		t.Fatal("expected at least one file in theme")
	}
	if !contains(resp.Files, "theme.json") {
		t.Fatalf("expected theme.json in files, got %v", resp.Files)
	}
}

func TestThemeFileRead(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)
	createTheme(t, f, token, "read-test")

	w := f.request(t, "GET", "/_admin/api/themes/files?name=read-test&path=theme.json", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Content string `json:"content"`
		Path    string `json:"path"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp.Content, "read-test") {
		t.Fatalf("expected theme name in content, got: %s", resp.Content)
	}
}

func TestThemeFileSave(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)
	createTheme(t, f, token, "save-test")

	body := `{"content":"updated content"}`
	w := f.request(t, "PUT", "/_admin/api/themes/files?name=save-test&path=newfile.txt", body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	w2 := f.request(t, "GET", "/_admin/api/themes/files?name=save-test&path=newfile.txt", "", token)
	if w2.Code != http.StatusOK {
		t.Fatalf("reading saved file: %d: %s", w2.Code, w2.Body.String())
	}

	var resp struct {
		Content string `json:"content"`
	}
	json.Unmarshal(w2.Body.Bytes(), &resp)
	if resp.Content != "updated content" {
		t.Fatalf("expected 'updated content', got %q", resp.Content)
	}
}

func TestThemeFileTraversal(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)
	createTheme(t, f, token, "traversal-test")

	w := f.request(t, "GET", "/_admin/api/themes/files?name=traversal-test&path=../../../etc/passwd", "", token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for path traversal, got %d: %s", w.Code, w.Body.String())
	}
}

func TestThemeFilesNotFound(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/themes/files?name=nonexistent", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestThemeFilesMissingName(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/themes/files", "", token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestThemeFilesMissingPathOnPut(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)
	createTheme(t, f, token, "put-test")

	w := f.request(t, "PUT", "/_admin/api/themes/files?name=put-test", `{"content":"x"}`, token)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
