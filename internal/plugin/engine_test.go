package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/d5/tengo/v2"
	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

// ---------------------------------------------------------------------------
// Compilation
// ---------------------------------------------------------------------------

func TestCompilePlugin(t *testing.T) {
	e, err := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if err != nil {
		t.Fatal(err)
	}

	src := []byte(`
plugin_name := "Test Plugin"
plugin_version := "1.0.0"
plugin_description := "A test plugin"
editor_buttons := [{id: "hello", label: "Say Hello"}]
admin_tools := [{id: "admin-page", label: "Admin Page", min_role: "editor"}]
page_types := [{id: "custom", label: "Custom Page"}]
sidebar_widgets := [{id: "stats", label: "Stats", page_types: ["page", "post"]}]
filters := [{name: "sanitize", stage: "pre_publish", order: 10}]
triggers := [{name: "notify", event: "pre_publish"}]
`)

	meta, compiled, err := e.compilePlugin("test", src)
	if err != nil {
		t.Fatal(err)
	}
	_ = compiled

	if meta.ID != "test" {
		t.Fatalf("expected id 'test', got %s", meta.ID)
	}
	if meta.Name != "Test Plugin" {
		t.Fatalf("expected name 'Test Plugin', got %s", meta.Name)
	}
	if len(meta.Capabilities.EditorButtons) != 1 {
		t.Fatalf("expected 1 editor button, got %d", len(meta.Capabilities.EditorButtons))
	}
	if meta.Capabilities.EditorButtons[0].ID != "hello" {
		t.Fatalf("expected button id 'hello', got %s", meta.Capabilities.EditorButtons[0].ID)
	}
	if len(meta.Capabilities.AdminTools) != 1 {
		t.Fatalf("expected 1 admin tool, got %d", len(meta.Capabilities.AdminTools))
	}
	if meta.Capabilities.AdminTools[0].MinRole != "editor" {
		t.Fatalf("expected min_role 'editor', got %s", meta.Capabilities.AdminTools[0].MinRole)
	}
	if len(meta.Capabilities.PageTypes) != 1 {
		t.Fatalf("expected 1 page type, got %d", len(meta.Capabilities.PageTypes))
	}
	if len(meta.Capabilities.Filters) != 1 {
		t.Fatalf("expected 1 filter, got %d", len(meta.Capabilities.Filters))
	}
	if len(meta.Capabilities.Triggers) != 1 {
		t.Fatalf("expected 1 trigger, got %d", len(meta.Capabilities.Triggers))
	}
}

func TestCompileError(t *testing.T) {
	e, err := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		src  []byte
	}{
		{"malformed syntax", []byte(`plugin_name := "bad` + "\n")},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := e.compilePlugin("test", tc.src)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Invoke
// ---------------------------------------------------------------------------

func TestPluginInvoke(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if err := e.RegisterPlugin("invoke-test", []byte(`
plugin_name := "Invoke Test"
result := {}
if action == "invoke" {
	if args.capability == "echo" {
		result = args
	}
}
`)); err != nil {
		t.Fatal(err)
	}

	result, err := e.Invoke("invoke-test", map[string]interface{}{
		"capability": "echo",
		"foo":        "bar",
	})
	if err != nil {
		t.Fatal(err)
	}
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map, got %T", result)
	}
	if m["foo"] != "bar" {
		t.Fatalf("expected foo=bar, got %v", m["foo"])
	}
}

func TestInvokeUnknownPlugin(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	_, err := e.Invoke("nope", nil)
	if err == nil {
		t.Fatal("expected error for unknown plugin")
	}
}

func TestInvokeFailedPlugin(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	e.registerFailed("broken", "compile error: unresolved reference 'x'")
	_, err := e.Invoke("broken", nil)
	if err == nil {
		t.Fatal("expected error for failed plugin")
	}
}

func TestInvokeNoResult(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if err := e.RegisterPlugin("silent", []byte(`
plugin_name := "Silent"
`)); err != nil {
		t.Fatal(err)
	}
	result, err := e.Invoke("silent", nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Fatalf("expected nil result, got %v", result)
	}
}

// ---------------------------------------------------------------------------
// Filter / Trigger pipeline
// ---------------------------------------------------------------------------

func TestRunFilter(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if err := e.RegisterPlugin("sanitizer", []byte(`
text := import("text")
plugin_name := "Sanitizer"
result := {}
filters := [{name: "strip-x", stage: "pre_publish", order: 1}]
if action == "invoke" && args.capability == "filters" && args.name == "strip-x" {
	result = {content: text.replace(args.content, "x", "")}
}
`)); err != nil {
		t.Fatal(err)
	}

	out, err := e.RunFilter("sanitizer", "strip-x", "xoxo", "editor")
	if err != nil {
		t.Fatal(err)
	}
	if out != "oo" {
		t.Fatalf("expected 'oo', got %q", out)
	}
}

func TestRunFilterUnknown(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if err := e.RegisterPlugin("p", []byte(`plugin_name := "P"`)); err != nil {
		t.Fatal(err)
	}
	out, err := e.RunFilter("p", "nope", "hello", "editor")
	if err != nil {
		t.Fatal(err)
	}
	if out != "hello" {
		t.Fatalf("expected original content, got %q", out)
	}
}

func TestRunFilterPluginNotFound(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	out, err := e.RunFilter("nope", "f", "hello", "editor")
	if err == nil {
		t.Fatal("expected error")
	}
	if out != "hello" {
		t.Fatalf("expected original content on error, got %q", out)
	}
}

func TestRunTriggerAllows(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if err := e.RegisterPlugin("checker", []byte(`
plugin_name := "Checker"
result := {}
triggers := [{name: "check", event: "pre_publish"}]
if action == "invoke" && args.capability == "triggers" && args.name == "check" {
	result = {allow: true}
}
`)); err != nil {
		t.Fatal(err)
	}

	allow, msg, err := e.RunTrigger("checker", "check", "pre_publish", nil, testUser("editor"))
	if err != nil {
		t.Fatal(err)
	}
	if !allow {
		t.Fatalf("expected allow=true, got false (msg=%q)", msg)
	}
}

func TestRunTriggerBlocks(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if err := e.RegisterPlugin("blocker", []byte(`
plugin_name := "Blocker"
result := {}
triggers := [{name: "block", event: "pre_publish"}]
if action == "invoke" && args.capability == "triggers" && args.name == "block" {
	result = {allow: false, "error": "not ready"}
}
`)); err != nil {
		t.Fatal(err)
	}

	allow, msg, err := e.RunTrigger("blocker", "block", "pre_publish", nil, testUser("editor"))
	if err != nil {
		t.Fatal(err)
	}
	if allow {
		t.Fatal("expected allow=false")
	}
	if msg != "not ready" {
		t.Fatalf("expected msg 'not ready', got %q", msg)
	}
}

func TestRunTriggerPluginNotFound(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	allow, msg, err := e.RunTrigger("nope", "x", "pre_publish", nil, testUser("editor"))
	if err == nil {
		t.Fatal("expected error")
	}
	if !allow {
		t.Fatal("expected allow=true on error")
	}
	if msg != "" {
		t.Fatalf("expected empty msg, got %q", msg)
	}
}

// ---------------------------------------------------------------------------
// CheckRole
// ---------------------------------------------------------------------------

func TestCheckRole(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if err := e.RegisterPlugin("tools", []byte(`
plugin_name := "Tools"
admin_tools := [
	{id: "admin-only", label: "Admin Only", min_role: "administrator"},
	{id: "editor-allowed", label: "Editor", min_role: "editor"}
]
`)); err != nil {
		t.Fatal(err)
	}

	if !e.CheckRole("tools", "admin-only", testUser("administrator")) {
		t.Fatal("admin should have access to admin-only tool")
	}
	if e.CheckRole("tools", "admin-only", testUser("editor")) {
		t.Fatal("editor should NOT have access to admin-only tool")
	}
	if !e.CheckRole("tools", "editor-allowed", testUser("editor")) {
		t.Fatal("editor should have access to editor-allowed tool")
	}
	if e.CheckRole("tools", "editor-allowed", testUser("author")) {
		t.Fatal("author should NOT have access to editor-allowed tool")
	}
	if e.CheckRole("nope", "x", testUser("administrator")) {
		t.Fatal("should return false for unknown plugin")
	}
	if e.CheckRole("tools", "x", testUser("administrator")) {
		t.Fatal("should return false for unknown tool")
	}
}

// ---------------------------------------------------------------------------
// Capability helpers
// ---------------------------------------------------------------------------

func TestHasCapability(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if err := e.RegisterPlugin("multi", []byte(`
plugin_name := "Multi"
editor_buttons := [{id: "b1", label: "B1"}]
filters := [{name: "f1", stage: "pre_publish", order: 1}]
`)); err != nil {
		t.Fatal(err)
	}

	if !e.HasCapability("multi", "editor_buttons") {
		t.Fatal("expected editor_buttons")
	}
	if !e.HasCapability("multi", "filters") {
		t.Fatal("expected filters")
	}
	if e.HasCapability("multi", "triggers") {
		t.Fatal("expected no triggers")
	}
	if e.HasCapability("multi", "admin_tools") {
		t.Fatal("expected no admin_tools")
	}
	if e.HasCapability("nope", "editor_buttons") {
		t.Fatal("expected false for unknown plugin")
	}
}

func TestHasCapabilityByFilter(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if e.HasCapabilityByFilter("pre_publish") {
		t.Fatal("expected false with no plugins")
	}

	if err := e.RegisterPlugin("f", []byte(`
plugin_name := "F"
filters := [{name: "x", stage: "pre_publish", order: 1}]
`)); err != nil {
		t.Fatal(err)
	}
	if !e.HasCapabilityByFilter("pre_publish") {
		t.Fatal("expected true after registering filter plugin")
	}
	if e.HasCapabilityByFilter("post_publish") {
		t.Fatal("expected false for post_publish")
	}
}

func TestHasTriggerByEvent(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if e.HasTriggerByEvent("pre_publish") {
		t.Fatal("expected false with no plugins")
	}

	if err := e.RegisterPlugin("t", []byte(`
plugin_name := "T"
triggers := [{name: "x", event: "pre_publish"}]
`)); err != nil {
		t.Fatal(err)
	}
	if !e.HasTriggerByEvent("pre_publish") {
		t.Fatal("expected true")
	}
	if e.HasTriggerByEvent("post_publish") {
		t.Fatal("expected false for post_publish")
	}
}

// ---------------------------------------------------------------------------
// Concurrent invoke
// ---------------------------------------------------------------------------

func TestConcurrentInvoke(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if err := e.RegisterPlugin("counter", []byte(`
plugin_name := "Counter"
result := 0
if action == "invoke" && args.capability == "get" {
	result = 42
}
`)); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := e.Invoke("counter", map[string]interface{}{"capability": "get"})
			if err != nil {
				t.Error(err)
				return
			}
			if r != int64(42) && r != float64(42) {
				t.Errorf("unexpected result: %v (type %T)", r, r)
			}
		}()
	}
	wg.Wait()
}

// ---------------------------------------------------------------------------
// Load from disk
// ---------------------------------------------------------------------------

func TestLoadPluginFromDisk(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hello.tengo"), []byte(`
plugin_name := "Hello Plugin"
plugin_version := "0.1.0"
plugin_description := "Says hello"
`), 0644); err != nil {
		t.Fatal(err)
	}

	e := &Engine{
		plugins: make(map[string]*PluginInstance),
		dir:     dir,
		mods:    tengo.NewModuleMap(),
	}

	if err := e.Load("hello"); err != nil {
		t.Fatal(err)
	}
	p := e.Get("hello")
	if p == nil {
		t.Fatal("expected plugin to be loaded")
	}
	if p.Meta.Name != "Hello Plugin" {
		t.Fatalf("expected 'Hello Plugin', got %s", p.Meta.Name)
	}
}

func TestLoadAllFromDisk(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.tengo"), []byte(`plugin_name := "A"`), 0644)
	os.WriteFile(filepath.Join(dir, "b.tengo"), []byte(`plugin_name := "B"`), 0644)

	e := &Engine{
		plugins: make(map[string]*PluginInstance),
		dir:     dir,
		mods:    tengo.NewModuleMap(),
	}

	if err := e.LoadAll(); err != nil {
		t.Fatal(err)
	}
	if len(e.plugins) != 2 {
		t.Fatalf("expected 2 plugins, got %d", len(e.plugins))
	}
}

func TestLoadAllContinuesOnError(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "bad.tengo"), []byte(`plugin_name := unclosed`), 0644)
	os.WriteFile(filepath.Join(dir, "good.tengo"), []byte(`plugin_name := "Good"`), 0644)

	e := &Engine{
		plugins: make(map[string]*PluginInstance),
		dir:     dir,
		mods:    tengo.NewModuleMap(),
	}

	err := e.LoadAll()
	if err == nil {
		t.Fatal("expected aggregate error")
	}
	if len(e.plugins) != 2 {
		t.Fatalf("expected 2 plugins (1 good + 1 failed), got %d", len(e.plugins))
	}
	if e.plugins["good"].Meta.Error != "" {
		t.Fatalf("good plugin should have no error, got: %s", e.plugins["good"].Meta.Error)
	}
	if e.plugins["good"].Meta.Name != "Good" {
		t.Fatalf("expected name 'Good', got %s", e.plugins["good"].Meta.Name)
	}
	if e.plugins["bad"].Meta.Error == "" {
		t.Fatal("bad plugin should have error message")
	}
}

func TestLoadAllIgnoresNonTengo(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "readme.txt"), []byte(`ignore`), 0644)
	os.WriteFile(filepath.Join(dir, "p.tengo"), []byte(`plugin_name := "P"`), 0644)

	e := &Engine{
		plugins: make(map[string]*PluginInstance),
		dir:     dir,
		mods:    tengo.NewModuleMap(),
	}

	if err := e.LoadAll(); err != nil {
		t.Fatal(err)
	}
	if len(e.plugins) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(e.plugins))
	}
}

// ---------------------------------------------------------------------------
// List
// ---------------------------------------------------------------------------

func TestLoadExamplePlugins(t *testing.T) {
	examples := []struct {
		file       string
		id         string
		expectName string
		capName    string
		needsDB    bool
	}{
		{file: "../../plugins/tip-box.tengo", id: "tip-box", expectName: "Tip Box", capName: "editor_buttons"},
		{file: "../../plugins/auto-link.tengo", id: "auto-link", expectName: "Auto Link", capName: "filters"},
		{file: "../../plugins/log-publish.tengo", id: "log-publish", expectName: "Log Publish", capName: "triggers", needsDB: true},
		{file: "../../plugins/content-audit.tengo", id: "content-audit", expectName: "Content Audit", capName: "admin_tools", needsDB: true},
		{file: "../../plugins/page-contact.tengo", id: "page-contact", expectName: "Contact Page", capName: "page_types"},
		{file: "../../plugins/recent-posts.tengo", id: "recent-posts", expectName: "Recent Posts", capName: "sidebar_widgets", needsDB: true},
	}

	for _, ex := range examples {
		t.Run(ex.id, func(t *testing.T) {
			src, err := os.ReadFile(ex.file)
			if err != nil {
				t.Fatal(err)
			}
			var db *database.DB
			if ex.needsDB {
				db, err = database.Open(":memory:")
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { db.Close() })
				if err := db.RunMigrations(); err != nil {
					t.Fatal(err)
				}
			}
			e, err := NewEngine(&config.Config{DataDir: t.TempDir()}, db)
			if err != nil {
				t.Fatal(err)
			}
			if err := e.RegisterPlugin(ex.id, src); err != nil {
				t.Fatalf("compile error: %s", err)
			}
			p := e.Get(ex.id)
			if p == nil {
				t.Fatal("plugin not registered")
			}
			if p.Meta.Name != ex.expectName {
				t.Fatalf("expected name %q, got %q", ex.expectName, p.Meta.Name)
			}
			if !e.HasCapability(ex.id, ex.capName) {
				t.Fatalf("expected capability %s", ex.capName)
			}
		})
	}
}

func TestInvokeExampleContentAudit(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}

	// Create a site and some published pages so the query has data.
	site, err := db.CreateSite("Test", "example.com", 1)
	if err != nil {
		t.Fatal(err)
	}
	for i, title := range []string{"First Post", "Second Post", "Third Post"} {
		pg := models.Page{
			SiteID:  site.ID,
			Title:   title,
			Slug:    fmt.Sprintf("post-%d", i+1),
			Type:    "page",
			Status:  "published",
			Content: "<p>" + title + " content with several words for counting.</p>",
		}
		if _, err := db.CreatePage(&pg); err != nil {
			t.Fatal(err)
		}
	}

	src, err := os.ReadFile("../../plugins/content-audit.tengo")
	if err != nil {
		t.Fatal(err)
	}

	e, err := NewEngine(&config.Config{DataDir: t.TempDir()}, db)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.RegisterPlugin("content-audit", src); err != nil {
		t.Fatalf("compile error: %s", err)
	}

	result, err := e.Invoke("content-audit", map[string]interface{}{
		"capability": "admin_tools",
		"method":     "page",
		"tool_id":    "content-audit",
	})
	if err != nil {
		t.Fatalf("invoke error: %s", err)
	}

	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map result, got %T", result)
	}
	html, ok := m["html"].(string)
	if !ok {
		t.Fatalf("expected html string in result, got %T", m["html"])
	}
	if !strings.Contains(html, "First Post") {
		t.Fatalf("expected 'First Post' in HTML, got: %s", html)
	}
	if !strings.Contains(html, "3 pages") {
		t.Fatalf("expected '3 pages' in HTML, got: %s", html)
	}

	js, ok := m["js"].(string)
	if !ok {
		t.Fatalf("expected js string in result, got %T", m["js"])
	}
	if !strings.HasPrefix(js, "document.getElementById") {
		t.Fatalf("expected JS starting with getElementById, got: %s", js)
	}
}

func TestList(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	if len(e.List()) != 0 {
		t.Fatal("expected empty list")
	}
	e.RegisterPlugin("a", []byte(`plugin_name := "A"`))
	e.RegisterPlugin("b", []byte(`plugin_name := "B"`))
	if len(e.List()) != 2 {
		t.Fatalf("expected 2, got %d", len(e.List()))
	}
	if e.List()[0].Meta.ID != "a" {
		t.Fatalf("expected sorted by ID; first should be 'a', got %s", e.List()[0].Meta.ID)
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func testUser(role string) *models.User {
	return &models.User{
		ID:          1,
		Email:       "test@test.com",
		DisplayName: "Test",
		Role:        role,
	}
}
