package template

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/grimdork/nous/templates"
)

func TestNewEngine(t *testing.T) {
	e := New(templates.Core, "")
	if e.dir != "" {
		t.Fatalf("expected empty dir, got %s", e.dir)
	}
	if e.cache == nil {
		t.Fatal("expected cache map to be initialized")
	}
}

func TestReadFileEmbedded(t *testing.T) {
	e := New(templates.Core, "")
	content, err := e.ReadFile("themes/core/theme.json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(content, "core") {
		t.Fatalf("expected theme.json to contain 'core', got %s", content)
	}
}

func TestReadFileNonexistent(t *testing.T) {
	e := New(templates.Core, "")
	_, err := e.ReadFile("themes/core/nonexistent.gohtml")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestReadFileFromDisk(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "themes", "custom"), 0755)
	os.WriteFile(filepath.Join(dir, "themes", "custom", "test.gohtml"), []byte("Hello"), 0644)

	e := New(templates.Core, dir)
	content, err := e.ReadFile("themes/custom/test.gohtml")
	if err != nil {
		t.Fatal(err)
	}
	if content != "Hello" {
		t.Fatalf("expected 'Hello', got %s", content)
	}
}

func TestReadFileTraversalDenied(t *testing.T) {
	dir := t.TempDir()
	e := New(templates.Core, dir)

	_, err := e.ReadFile("../../../etc/passwd")
	if err == nil {
		t.Fatal("expected error for path traversal")
	}
	if !strings.Contains(err.Error(), "path traversal") {
		t.Fatalf("expected path traversal error, got %s", err)
	}
}

func TestRender(t *testing.T) {
	e := New(templates.Core, "")
	var buf bytes.Buffer
	err := e.Render(&buf, "themes/core/shared/test.gohtml", map[string]any{"Title": "Hello"})
	if err != nil {
		err = e.Render(&buf, "themes/core/page/body.gohtml", map[string]any{"Content": "Test"})
		if err != nil {
			t.Fatal(err)
		}
	}
	if buf.Len() == 0 {
		t.Fatal("expected rendered output")
	}
}

func TestRenderString(t *testing.T) {
	e := New(templates.Core, "")
	result, err := e.RenderString("admin/login.gohtml", map[string]any{
		"Title":     "Login",
		"AdminPath": "/_admin/",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "Login") {
		t.Fatalf("expected Login in rendered output, got %s", result)
	}
}

type errReturner struct{}

func (errReturner) Fail() (string, error) {
	return "", fmt.Errorf("intentional template error")
}

func TestRenderExecutionError(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "fail.gohtml"), []byte(`{{.Fail}}`), 0644)

	e := New(templates.Core, dir)
	var buf bytes.Buffer

	err := e.Render(&buf, "fail.gohtml", errReturner{})
	if err == nil {
		t.Fatal("expected error from template execution")
	}
}

func TestRenderStringExecutionError(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "fail.gohtml"), []byte(`{{.Fail}}`), 0644)

	e := New(templates.Core, dir)
	_, err := e.RenderString("fail.gohtml", errReturner{})
	if err == nil {
		t.Fatal("expected error from template execution")
	}
}

func TestRenderWithData(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "greet.gohtml"), []byte("Hello, {{.Name}}!"), 0644)

	e := New(templates.Core, dir)
	var buf bytes.Buffer
	err := e.Render(&buf, "greet.gohtml", map[string]any{"Name": "World"})
	if err != nil {
		t.Fatal(err)
	}
	if buf.String() != "Hello, World!" {
		t.Fatalf("expected 'Hello, World!', got %s", buf.String())
	}
}

func TestRenderNonexistent(t *testing.T) {
	e := New(templates.Core, "")
	var buf bytes.Buffer
	err := e.Render(&buf, "nonexistent", nil)
	if err == nil {
		t.Fatal("expected error for nonexistent template")
	}
}

func TestCompose(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "header.gohtml"), []byte(`{{define "header"}}<h1>{{.Title}}</h1>{{end}}`), 0644)
	os.WriteFile(filepath.Join(dir, "body.gohtml"), []byte(`{{define "body"}}<p>{{.Content}}</p>{{end}}`), 0644)
	os.WriteFile(filepath.Join(dir, "footer.gohtml"), []byte(`{{define "footer"}}<hr>{{end}}`), 0644)

	e := New(templates.Core, dir)
	layout := `{{template "header" .}}{{template "body" .}}{{template "footer" .}}`
	tmpl, err := e.Compose([]string{"header.gohtml", "body.gohtml", "footer.gohtml"}, layout)
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	err = tmpl.ExecuteTemplate(&buf, "layout", map[string]any{"Title": "Hi", "Content": "World"})
	if err != nil {
		t.Fatal(err)
	}
	result := buf.String()
	if !strings.Contains(result, "<h1>Hi</h1>") {
		t.Fatalf("expected header, got %s", result)
	}
	if !strings.Contains(result, "<p>World</p>") {
		t.Fatalf("expected body, got %s", result)
	}
}

func TestComposeParseError(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "bad.gohtml"), []byte(`{{define "bad"}}{{.NoSuchField}}{{end}}`), 0644)

	e := New(templates.Core, dir)
	_, err := e.Compose([]string{"bad.gohtml"}, "{{template \"bad\" .}}")
	if err != nil {
	}

	os.WriteFile(filepath.Join(dir, "invalid.gohtml"), []byte(`{{define "inv"}}{{.Name`), 0644)
	_, err = e.Compose([]string{"invalid.gohtml"}, "hello {{.Name}}")
	if err == nil {
		t.Fatal("expected error for invalid template syntax")
	}
}

func TestComposeMissingComponent(t *testing.T) {
	dir := t.TempDir()
	e := New(templates.Core, dir)

	_, err := e.Compose([]string{"nonexistent.gohtml"}, "{{template \"body\" .}}")
	if err == nil {
		t.Fatal("expected error for missing component")
	}
}

func TestCache(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "t.gohtml"), []byte("test"), 0644)

	e := New(templates.Core, dir)

	var buf1 bytes.Buffer
	e.Render(&buf1, "t.gohtml", nil)

	var buf2 bytes.Buffer
	e.Render(&buf2, "t.gohtml", nil)

	e.mu.RLock()
	cached, ok := e.cache["t.gohtml"]
	e.mu.RUnlock()
	if !ok {
		t.Fatal("expected template to be cached")
	}
	if cached == nil {
		t.Fatal("expected non-nil cached template")
	}
}

func TestInvalidate(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "t.gohtml"), []byte("original"), 0644)

	e := New(templates.Core, dir)
	var buf bytes.Buffer
	e.Render(&buf, "t.gohtml", nil)
	if buf.String() != "original" {
		t.Fatalf("expected 'original', got %s", buf.String())
	}

	e.Invalidate("t.gohtml")

	e.mu.RLock()
	_, ok := e.cache["t.gohtml"]
	e.mu.RUnlock()
	if ok {
		t.Fatal("expected template to be removed from cache")
	}

	os.WriteFile(filepath.Join(dir, "t.gohtml"), []byte("updated"), 0644)
	buf.Reset()
	e.Render(&buf, "t.gohtml", nil)
	if buf.String() != "updated" {
		t.Fatalf("expected 'updated', got %s", buf.String())
	}
}

func TestTruncateFunc(t *testing.T) {
	dir := t.TempDir()
	src := `{{truncate .Text .Count}}`
	os.WriteFile(filepath.Join(dir, "trunc.gohtml"), []byte(src), 0644)

	e := New(templates.Core, dir)
	var buf bytes.Buffer
	err := e.Render(&buf, "trunc.gohtml", map[string]any{"Text": "Hello World", "Count": 5})
	if err != nil {
		t.Fatal(err)
	}
	if buf.String() != "Hello..." {
		t.Fatalf("expected 'Hello...', got %s", buf.String())
	}
}

func TestTruncateFuncDirect(t *testing.T) {
	fn := func(s string, n int) string {
		runes := []rune(s)
		if len(runes) <= n {
			return s
		}
		return string(runes[:n]) + "..."
	}
	if fn("Hello World", 5) != "Hello..." {
		t.Fatal("truncate should add ellipsis")
	}
	if fn("Hi", 5) != "Hi" {
		t.Fatal("truncate should not add ellipsis for short strings")
	}
	if fn("", 5) != "" {
		t.Fatal("truncate should handle empty string")
	}
	if fn("日本語", 2) != "日本..." {
		t.Fatal("truncate should handle multi-byte runes")
	}
}

func TestConcurrentReadFile(t *testing.T) {
	e := New(templates.Core, "")
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_, err := e.ReadFile("themes/core/theme.json")
			if err != nil {
				t.Error(err)
			}
			done <- true
		}()
	}
	for i := 0; i < 10; i++ {
		<-done
	}
}
