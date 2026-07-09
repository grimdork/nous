package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/grimdork/nous/internal/models"
	"github.com/grimdork/nous/internal/plugin"
	"golang.org/x/crypto/bcrypt"
)

// ---------------------------------------------------------------------------
// Fixture helpers — shared across plugins_*_test.go
// ---------------------------------------------------------------------------

func newTestFixtureWithPlugins(t *testing.T) *testFixture {
	t.Helper()
	f := newTestFixture(t)

	pe, err := plugin.NewEngine(f.cfg, f.db)
	if err != nil {
		t.Fatalf("creating plugin engine: %s", err)
	}
	f.handler.SetPluginEngine(pe)

	if err := pe.RegisterPlugin("test-plugin", []byte(`
plugin_name := "Test Plugin"
plugin_version := "1.0.0"
plugin_description := "A plugin for testing"
result := {}
editor_buttons := [{id: "btn1", label: "Button 1"}]
admin_tools := [{id: "admin-page", label: "Admin Page", min_role: "editor"}]
filters := [{name: "sanitize", stage: "pre_publish", order: 1}]
if action == "invoke" {
	if args.capability == "editor_buttons" && args.button_id == "btn1" {
		result = {html: "<p>Hello</p>"}
	}
	if args.capability == "admin_tools" && args.tool_id == "admin-page" && args.method == "page" {
		result = {html: "<h1>Admin</h1>", js: "console.log('ok')"}
	}
	if args.capability == "admin_tools" && args.tool_id == "admin-page" && args.method == "rpc" {
		result = {data: {ok: true}}
	}
	if args.capability == "filters" && args.name == "sanitize" {
		result = {content: "filtered"}
	}
}
`)); err != nil {
		t.Fatalf("registering test plugin: %s", err)
	}

	return f
}

func (f *testFixture) loginAs(t *testing.T, email, password, role string) (int64, string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("generating hash: %s", err)
	}
	u, err := f.db.CreateUser(email, string(hash), email, role)
	if err != nil {
		t.Fatalf("creating user %s: %s", email, err)
	}
	sess, err := f.sessions.Create(u.ID, "127.0.0.1")
	if err != nil {
		t.Fatalf("creating session: %s", err)
	}
	return u.ID, sess.Token
}

func newTestFixtureWithContentAudit(t *testing.T) *testFixture {
	t.Helper()
	f := newTestFixture(t)

	for i, title := range []string{"First Post", "Second Post", "Third Post"} {
		pg := models.Page{
			SiteID:  f.siteID,
			Title:   title,
			Slug:    fmt.Sprintf("post-%d", i+1),
			Type:    "page",
			Status:  "published",
			Content: "<p>" + title + " content with several words for counting.</p>",
		}
		if _, err := f.db.CreatePage(&pg); err != nil {
			t.Fatalf("creating page %q: %s", title, err)
		}
	}

	pe, err := plugin.NewEngine(f.cfg, f.db)
	if err != nil {
		t.Fatalf("creating plugin engine: %s", err)
	}

	src, err := os.ReadFile("../../plugins/net.grimdork.content-audit/main.tengo")
	if err != nil {
		t.Fatalf("reading content-audit main.tengo: %s", err)
	}
	if err := pe.RegisterPlugin("net.grimdork.content-audit", src); err != nil {
		t.Fatalf("registering content-audit: %s", err)
	}

	f.handler.SetPluginEngine(pe)
	return f
}

// ---------------------------------------------------------------------------
// List / Get
// ---------------------------------------------------------------------------

func TestListPlugins(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/plugins", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Plugins []plugin.PluginMeta `json:"plugins"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error: %s", err)
	}
	if len(resp.Plugins) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(resp.Plugins))
	}
	if resp.Plugins[0].ID != "test-plugin" {
		t.Fatalf("expected id 'test-plugin', got %s", resp.Plugins[0].ID)
	}
	if len(resp.Plugins[0].Capabilities.EditorButtons) != 1 {
		t.Fatalf("expected 1 editor button, got %d", len(resp.Plugins[0].Capabilities.EditorButtons))
	}
}

func TestListPluginsEmpty(t *testing.T) {
	f := newTestFixture(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/plugins", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Plugins []plugin.PluginMeta `json:"plugins"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error: %s", err)
	}
	if len(resp.Plugins) != 0 {
		t.Fatalf("expected 0 plugins, got %d", len(resp.Plugins))
	}
}

func TestGetPlugin(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/plugins/test-plugin", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Plugin plugin.PluginMeta `json:"plugin"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error: %s", err)
	}
	if resp.Plugin.ID != "test-plugin" {
		t.Fatalf("expected id 'test-plugin', got %s", resp.Plugin.ID)
	}
}

func TestGetPluginNotFound(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	w := f.request(t, "GET", "/_admin/api/plugins/nope", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// Invoke
// ---------------------------------------------------------------------------

func TestInvokePluginEditor(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	body := `{"args":{"capability":"editor_buttons","button_id":"btn1","selection":"selected text"}}`
	w := f.request(t, "POST", "/_admin/api/plugins/test-plugin", body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Result map[string]interface{} `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error: %s", err)
	}
	html, ok := resp.Result["html"].(string)
	if !ok {
		t.Fatalf("expected result.html string, got %v", resp.Result)
	}
	if html != "<p>Hello</p>" {
		t.Fatalf("expected '<p>Hello</p>', got %q", html)
	}
}

func TestInvokePluginAdminPage(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	body := `{"args":{"capability":"admin_tools","method":"page","tool_id":"admin-page"}}`
	w := f.request(t, "POST", "/_admin/api/plugins/test-plugin", body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Result map[string]interface{} `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error: %s", err)
	}
	if resp.Result["html"] != "<h1>Admin</h1>" {
		t.Fatalf("unexpected html: %v", resp.Result["html"])
	}
}

func TestInvokePluginNotFound(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/plugins/nope", `{"args":{}}`, token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPluginPermissionDenied(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	_, token := f.loginAs(t, "author@test.com", "pass", "author")

	for _, path := range []string{
		"/_admin/api/plugins",
		"/_admin/api/plugins/test-plugin",
	} {
		t.Run(path, func(t *testing.T) {
			w := f.request(t, "GET", path, "", token)
			if w.Code != http.StatusForbidden {
				t.Fatalf("expected 403, got %d: %s", w.Code, w.Body.String())
			}
		})
	}

	t.Run("POST invoke", func(t *testing.T) {
		w := f.request(t, "POST", "/_admin/api/plugins/test-plugin", `{"args":{}}`, token)
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d: %s", w.Code, w.Body.String())
		}
	})
}

func TestPluginAdminRPC(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	body := `{"method":"admin-page","params":{"action":"list"}}`
	w := f.request(t, "POST", "/_admin/api/plugins/test-plugin/admin/rpc", body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Result map[string]interface{} `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error: %s", err)
	}
	data, ok := resp.Result["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected result.data map, got %v", resp.Result)
	}
	if data["ok"] != true {
		t.Fatalf("expected data.ok=true, got %v", data["ok"])
	}
}

func TestPluginAdminRPCNotFound(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/plugins/nope/admin/rpc", `{"method":"x"}`, token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// Content-audit
// ---------------------------------------------------------------------------

func TestInvokeContentAuditViaHandler(t *testing.T) {
	f := newTestFixtureWithContentAudit(t)
	token := f.login(t)

	body := `{"args":{"capability":"admin_tools","method":"page","tool_id":"content-audit"}}`
	w := f.request(t, "POST", "/_admin/api/plugins/net.grimdork.content-audit", body, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Result map[string]interface{} `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error: %s", err)
	}

	html, ok := resp.Result["html"].(string)
	if !ok {
		t.Fatalf("expected result.html string, got result=%v", resp.Result)
	}
	if !strings.Contains(html, "First Post") {
		t.Fatalf("expected 'First Post' in HTML, got: %s", html)
	}
	if !strings.Contains(html, "3 pages") {
		t.Fatalf("expected '3 pages' in HTML, got: %s", html)
	}

	js, ok := resp.Result["js"].(string)
	if !ok {
		t.Fatalf("expected result.js string, got result=%v", resp.Result)
	}
	if !strings.HasPrefix(js, "document.getElementById") {
		t.Fatalf("expected JS starting with getElementById, got: %s", js)
	}
}

// ---------------------------------------------------------------------------
// Enable / Disable
// ---------------------------------------------------------------------------

func TestDisablePlugin(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/plugins/test-plugin/disable", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	w = f.request(t, "GET", "/_admin/api/plugins", "", token)
	var resp struct {
		Plugins []plugin.PluginMeta `json:"plugins"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error: %s", err)
	}
	if len(resp.Plugins) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(resp.Plugins))
	}
	if resp.Plugins[0].Enabled {
		t.Fatal("expected plugin to show as disabled")
	}

	w = f.request(t, "POST", "/_admin/api/plugins/test-plugin", `{"args":{"capability":"editor_buttons","button_id":"btn1"}}`, token)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 for disabled plugin, got %d: %s", w.Code, w.Body.String())
	}
}

func TestEnablePlugin(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	f.request(t, "POST", "/_admin/api/plugins/test-plugin/disable", "", token)

	w := f.request(t, "POST", "/_admin/api/plugins/test-plugin/enable", "", token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	w = f.request(t, "GET", "/_admin/api/plugins", "", token)
	var resp struct {
		Plugins []plugin.PluginMeta `json:"plugins"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error: %s", err)
	}
	if len(resp.Plugins) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(resp.Plugins))
	}
	if !resp.Plugins[0].Enabled {
		t.Fatal("expected plugin to show as enabled")
	}

	w = f.request(t, "POST", "/_admin/api/plugins/test-plugin", `{"args":{"capability":"editor_buttons","button_id":"btn1","selection":"selected text"}}`, token)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDisablePluginNotFound(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	w := f.request(t, "POST", "/_admin/api/plugins/nope/disable", "", token)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDisablePluginPermissionDenied(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	_, token := f.loginAs(t, "author@test.com", "pass", "author")

	w := f.request(t, "POST", "/_admin/api/plugins/test-plugin/disable", "", token)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", w.Code, w.Body.String())
	}
}

func TestEnablePluginPermissionDenied(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	_, token := f.loginAs(t, "author@test.com", "pass", "author")

	w := f.request(t, "POST", "/_admin/api/plugins/test-plugin/enable", "", token)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", w.Code, w.Body.String())
	}
}

func TestListPluginsShowsEnabledStatus(t *testing.T) {
	f := newTestFixtureWithPlugins(t)
	token := f.login(t)

	pe := f.handler.PluginEngine()
	pe.RegisterPlugin("extra", []byte(`plugin_name := "Extra"`))
	f.request(t, "POST", "/_admin/api/plugins/test-plugin/disable", "", token)

	w := f.request(t, "GET", "/_admin/api/plugins", "", token)
	var resp struct {
		Plugins []plugin.PluginMeta `json:"plugins"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error: %s", err)
	}

	enabledCount := 0
	disabledCount := 0
	for _, p := range resp.Plugins {
		if p.Enabled {
			enabledCount++
		} else {
			disabledCount++
		}
	}
	if enabledCount != 1 {
		t.Fatalf("expected 1 enabled plugin, got %d", enabledCount)
	}
	if disabledCount != 1 {
		t.Fatalf("expected 1 disabled plugin, got %d", disabledCount)
	}
}

