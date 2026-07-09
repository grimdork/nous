package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d5/tengo/v2"
	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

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
// Example plugins
// ---------------------------------------------------------------------------

func TestLoadExamplePlugins(t *testing.T) {
	examples := []struct {
		dir        string
		id         string
		expectName string
		capName    string
		needsDB    bool
	}{
		{dir: "../../plugins/net.grimdork.tip-box", id: "net.grimdork.tip-box", expectName: "Tip Box", capName: "editor_buttons"},
		{dir: "../../plugins/net.grimdork.auto-link", id: "net.grimdork.auto-link", expectName: "Auto Link", capName: "filters"},
		{dir: "../../plugins/net.grimdork.log-publish", id: "net.grimdork.log-publish", expectName: "Log Publish", capName: "triggers", needsDB: true},
		{dir: "../../plugins/net.grimdork.content-audit", id: "net.grimdork.content-audit", expectName: "Content Audit", capName: "admin_tools", needsDB: true},
		{dir: "../../plugins/net.grimdork.page-contact", id: "net.grimdork.page-contact", expectName: "Contact Page", capName: "page_types", needsDB: true},
		{dir: "../../plugins/net.grimdork.recent-posts", id: "net.grimdork.recent-posts", expectName: "Recent Posts", capName: "sidebar_widgets", needsDB: true},
	}

	for _, ex := range examples {
		t.Run(ex.id, func(t *testing.T) {
			var db *database.DB
			if ex.needsDB {
				var err error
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

			destDir := filepath.Join(e.dir, ex.id)
			if err := os.MkdirAll(destDir, 0755); err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(ex.dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				src, err := os.ReadFile(filepath.Join(ex.dir, entry.Name()))
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(destDir, entry.Name()), src, 0644); err != nil {
					t.Fatal(err)
				}
			}

			if err := e.LoadDir(ex.id); err != nil {
				t.Fatalf("load error: %s", err)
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

	src, err := os.ReadFile("../../plugins/net.grimdork.content-audit/main.tengo")
	if err != nil {
		t.Fatal(err)
	}

	e, err := NewEngine(&config.Config{DataDir: t.TempDir()}, db)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.RegisterPlugin("net.grimdork.content-audit", src); err != nil {
		t.Fatalf("compile error: %s", err)
	}

	result, err := e.Invoke("net.grimdork.content-audit", map[string]interface{}{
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

// ---------------------------------------------------------------------------
// List / State
// ---------------------------------------------------------------------------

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

func TestEnableDisable(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	e.RegisterPlugin("test", []byte(`plugin_name := "Test"`))

	p := e.Get("test")
	if p == nil || !p.Meta.Enabled {
		t.Fatal("expected plugin to be enabled by default")
	}

	if err := e.Disable("test"); err != nil {
		t.Fatalf("disable error: %s", err)
	}
	p = e.Get("test")
	if p.Meta.Enabled {
		t.Fatal("expected plugin to be disabled")
	}

	_, err := e.Invoke("test", nil)
	if err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("expected disabled error, got: %s", err)
	}

	e.Enable("test")
	p = e.Get("test")
	if !p.Meta.Enabled {
		t.Fatal("expected plugin to be re-enabled")
	}

	// RunFilter and RunTrigger should skip disabled plugins
	e.Disable("test")
	out, err := e.RunFilter("test", "f", "hello", "editor")
	if err != nil {
		t.Fatalf("RunFilter on disabled plugin should not error: %s", err)
	}
	if out != "hello" {
		t.Fatalf("RunFilter on disabled plugin should return content unchanged, got %q", out)
	}

	allow, msg, err := e.RunTrigger("test", "t", "pre_publish", nil, testUserLoad("editor"))
	if err != nil {
		t.Fatalf("RunTrigger on disabled plugin should not error: %s", err)
	}
	if !allow || msg != "" {
		t.Fatalf("RunTrigger on disabled plugin should return allow=true, got allow=%v msg=%q", allow, msg)
	}

	// HasCapabilityByFilter and HasTriggerByEvent should skip disabled plugins
	e.RegisterPlugin("filt", []byte(`filters := [{name: "f", stage: "pre_publish", order: 1}]`))
	e.RegisterPlugin("trig", []byte(`triggers := [{name: "t", event: "pre_publish"}]`))
	if !e.HasCapabilityByFilter("pre_publish") {
		t.Fatal("expected HasCapabilityByFilter true")
	}
	if !e.HasTriggerByEvent("pre_publish") {
		t.Fatal("expected HasTriggerByEvent true")
	}
	e.Disable("filt")
	e.Disable("trig")
	if e.HasCapabilityByFilter("pre_publish") {
		t.Fatal("expected HasCapabilityByFilter false after disable")
	}
	if e.HasTriggerByEvent("pre_publish") {
		t.Fatal("expected HasTriggerByEvent false after disable")
	}
}

func TestDisableUnknownPlugin(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	err := e.Disable("nope")
	if err == nil {
		t.Fatal("expected error for unknown plugin")
	}
}

func TestStatePersistence(t *testing.T) {
	dir := t.TempDir()
	e1, _ := NewEngine(&config.Config{DataDir: dir}, nil)
	e1.RegisterPlugin("a", []byte(`plugin_name := "A"`))
	e1.RegisterPlugin("b", []byte(`plugin_name := "B"`))

	e1.Disable("a")

	// Create a new engine loading from the same dir + state
	e2, _ := NewEngine(&config.Config{DataDir: dir}, nil)
	e2.RegisterPlugin("a", []byte(`plugin_name := "A"`))
	e2.RegisterPlugin("b", []byte(`plugin_name := "B"`))

	pa := e2.Get("a")
	if pa.Meta.Enabled {
		t.Fatal("expected 'a' to be disabled after state reload")
	}
	pb := e2.Get("b")
	if !pb.Meta.Enabled {
		t.Fatal("expected 'b' to be enabled after state reload")
	}
}

func TestListEnabledField(t *testing.T) {
	e, _ := NewEngine(&config.Config{DataDir: t.TempDir()}, nil)
	e.RegisterPlugin("a", []byte(`plugin_name := "A"`))
	e.RegisterPlugin("b", []byte(`plugin_name := "B"`))
	e.Disable("b")

	list := e.List()
	for _, p := range list {
		if p.Meta.ID == "b" && p.Meta.Enabled {
			t.Fatal("expected 'b' to show as disabled in list")
		}
		if p.Meta.ID == "a" && !p.Meta.Enabled {
			t.Fatal("expected 'a' to show as enabled in list")
		}
	}
}

func testUserLoad(role string) *models.User {
	return &models.User{
		ID:          1,
		Email:       "test@test.com",
		DisplayName: "Test",
		Role:        role,
	}
}
