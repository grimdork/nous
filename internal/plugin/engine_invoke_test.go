package plugin

import (
	"sync"
	"testing"

	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/models"
)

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
	if err != nil {
		t.Fatalf("expected no error for unknown plugin, got: %s", err)
	}
	if out != "hello" {
		t.Fatalf("expected original content, got %q", out)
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

	allow, msg, err := e.RunTrigger("checker", "check", "pre_publish", nil, testUserInvoke("editor"))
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

	allow, msg, err := e.RunTrigger("blocker", "block", "pre_publish", nil, testUserInvoke("editor"))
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
	allow, msg, err := e.RunTrigger("nope", "x", "pre_publish", nil, testUserInvoke("editor"))
	if err != nil {
		t.Fatalf("expected no error for unknown plugin, got: %s", err)
	}
	if !allow {
		t.Fatal("expected allow=true")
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

	if !e.CheckRole("tools", "admin-only", testUserInvoke("administrator")) {
		t.Fatal("admin should have access to admin-only tool")
	}
	if e.CheckRole("tools", "admin-only", testUserInvoke("editor")) {
		t.Fatal("editor should NOT have access to admin-only tool")
	}
	if !e.CheckRole("tools", "editor-allowed", testUserInvoke("editor")) {
		t.Fatal("editor should have access to editor-allowed tool")
	}
	if e.CheckRole("tools", "editor-allowed", testUserInvoke("author")) {
		t.Fatal("author should NOT have access to editor-allowed tool")
	}
	if e.CheckRole("nope", "x", testUserInvoke("administrator")) {
		t.Fatal("should return false for unknown plugin")
	}
	if e.CheckRole("tools", "x", testUserInvoke("administrator")) {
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

func testUserInvoke(role string) *models.User {
	return &models.User{
		ID:          1,
		Email:       "test@test.com",
		DisplayName: "Test",
		Role:        role,
	}
}
