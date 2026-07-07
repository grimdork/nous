package plugin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/d5/tengo/v2"
	"github.com/grimdork/nous/internal/config"
)

func TestCompilePlugin(t *testing.T) {
	e, err := NewEngine(&config.Config{
		DataDir: t.TempDir(),
	}, nil)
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

func TestPluginInvoke(t *testing.T) {
	e, err := NewEngine(&config.Config{
		DataDir: t.TempDir(),
	}, nil)
	if err != nil {
		t.Fatal(err)
	}

	src := []byte(`
plugin_name := "Invoke Test"
result := {}

if action == "register" {
}
if action == "invoke" {
	if args.capability == "echo" {
		result = args
	}
}
`)

	_, compiled, err := e.compilePlugin("invoke-test", src)
	if err != nil {
		t.Fatal(err)
	}

	e.mu.Lock()
	e.plugins["invoke-test"] = &PluginInstance{
		Meta:     PluginMeta{ID: "invoke-test", Name: "Invoke Test"},
		Compiled: compiled,
	}
	e.mu.Unlock()

	result, err := e.Invoke("invoke-test", map[string]interface{}{
		"capability": "echo",
		"foo":        "bar",
		"num":        42,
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

func TestPluginFromDisk(t *testing.T) {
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
