package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPluginPublicEndpointParsesForm(t *testing.T) {
	f := newTestFixture(t)

	pluginsDir := filepath.Join(f.cfg.DataDir, "plugins")
	if err := os.MkdirAll(pluginsDir, 0755); err != nil {
		t.Fatalf("mkdir plugins: %v", err)
	}

	script := `
plugin_name := "Echo Form"
plugin_handlers := [{method: "POST", path: "/submit"}]
result := undefined
if action == "invoke" {
	result = {
		status: 200,
		body: "{\"name\":\"" + args.form["name"] + "\",\"email\":\"" + args.form["email"] + "\"}"
	}
}
`
	if err := os.WriteFile(filepath.Join(pluginsDir, "echoform.tengo"), []byte(script), 0644); err != nil {
		t.Fatalf("write script: %v", err)
	}
	if err := f.handler.plugins.LoadAll(); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	f.handler.plugins.Enable("echoform")

	form := url.Values{}
	form.Set("name", "Alice")
	form.Set("email", "alice@example.com")
	req := httptest.NewRequest(http.MethodPost, "/_plugin/echoform/submit", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-CSRF-Token", f.csrfToken)
	req.AddCookie(&http.Cookie{Name: "csrf_token", Value: f.csrfToken})
	req.Host = "test.example.com"

	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"name":"Alice"`) || !strings.Contains(body, `"email":"alice@example.com"`) {
		t.Fatalf("expected parsed form values in response, got: %s", body)
	}
}
