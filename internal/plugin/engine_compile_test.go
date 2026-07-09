package plugin

import (
	"testing"

	"github.com/grimdork/nous/internal/config"
)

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
