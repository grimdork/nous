package template

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

var htmlTags = regexp.MustCompile("<[^>]*>")

type Engine struct {
	dir   string
	embed embed.FS
	cache map[string]*template.Template
	mu    sync.RWMutex
}

func New(embedFS embed.FS, dir string) *Engine {
	return &Engine{
		dir:   dir,
		embed: embedFS,
		cache: make(map[string]*template.Template),
	}
}

func (e *Engine) Render(w io.Writer, name string, data any) error {
	tmpl, err := e.load(name)
	if err != nil {
		return fmt.Errorf("template: loading %s: %w", name, err)
	}

	e.mu.RLock()
	t := tmpl
	e.mu.RUnlock()

	return t.Execute(w, data)
}

func (e *Engine) RenderString(name string, data any) (string, error) {
	tmpl, err := e.load(name)
	if err != nil {
		return "", fmt.Errorf("template: loading %s: %w", name, err)
	}

	e.mu.RLock()
	t := tmpl
	e.mu.RUnlock()

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (e *Engine) load(name string) (*template.Template, error) {
	e.mu.RLock()
	t, ok := e.cache[name]
	e.mu.RUnlock()
	if ok {
		return t, nil
	}

	content, err := e.ReadFile(name)
	if err != nil {
		return nil, err
	}

	funcs := template.FuncMap{
		"truncate": func(s string, n int) string {
			plain := htmlTags.ReplaceAllString(s, "")
			plain = strings.Join(strings.Fields(plain), " ")
			runes := []rune(plain)
			if len(runes) <= n {
				return plain
			}
			return string(runes[:n]) + "..."
		},
	}

	tmpl, err := template.New(name).Funcs(funcs).Parse(content)
	if err != nil {
		return nil, fmt.Errorf("template: parsing %s: %w", name, err)
	}

	e.mu.Lock()
	e.cache[name] = tmpl
	e.mu.Unlock()

	return tmpl, nil
}

func (e *Engine) ReadFile(name string) (string, error) {
	if e.dir != "" {
		name = filepath.Clean(name)
		path := filepath.Join(e.dir, name)
		if !strings.HasPrefix(path, filepath.Clean(e.dir)+string(filepath.Separator)) {
			return "", fmt.Errorf("template: path traversal denied: %s", name)
		}
		if _, err := os.Stat(path); err == nil {
			b, err := os.ReadFile(path)
			if err != nil {
				return "", err
			}
			return string(b), nil
		}
	}

	b, err := e.embed.ReadFile(name)
	if err != nil {
		return "", fmt.Errorf("template: reading %s: %w", name, err)
	}
	return string(b), nil
}

func (e *Engine) Compose(names []string, layout string) (*template.Template, error) {
	var combined strings.Builder

	for _, name := range names {
		content, err := e.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("template: composing %s: %w", name, err)
		}
		combined.WriteString(content)
		combined.WriteString("\n")
	}

	combined.WriteString(`{{define "layout"}}` + layout + `{{end}}`)

	funcs := template.FuncMap{
		"truncate": func(s string, n int) string {
			plain := htmlTags.ReplaceAllString(s, "")
			plain = strings.Join(strings.Fields(plain), " ")
			runes := []rune(plain)
			if len(runes) <= n {
				return plain
			}
			return string(runes[:n]) + "..."
		},
	}

	tmpl, err := template.New("").Funcs(funcs).Parse(combined.String())
	if err != nil {
		return nil, fmt.Errorf("template: parsing composed: %w", err)
	}

	return tmpl, nil
}

func (e *Engine) Invalidate(name string) {
	e.mu.Lock()
	delete(e.cache, name)
	e.mu.Unlock()
}

func (e *Engine) ListThemes() []string {
	themes := []string{"core"}
	if e.dir == "" {
		return themes
	}
	themeDir := filepath.Join(e.dir, "themes")
	entries, err := os.ReadDir(themeDir)
	if err != nil {
		return themes
	}
	for _, entry := range entries {
		if entry.IsDir() {
			if _, err := os.Stat(filepath.Join(themeDir, entry.Name(), "theme.json")); err == nil {
				themes = append(themes, entry.Name())
			}
		}
	}
	return themes
}

func (e *Engine) IsStockTheme(name string) bool {
	_, err := e.embed.ReadFile("themes/" + name + "/theme.json")
	return err == nil
}

func (e *Engine) ListEmbeddedThemes() []string {
	entries, err := e.embed.ReadDir("themes")
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			if _, err := e.embed.ReadFile("themes/" + entry.Name() + "/theme.json"); err == nil {
				names = append(names, entry.Name())
			}
		}
	}
	return names
}

func (e *Engine) CopyEmbeddedTheme(name, dstDir string) error {
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}
	prefix := "themes/" + name
	return fs.WalkDir(e.embed, prefix, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relPath, err := filepath.Rel(prefix, path)
		if err != nil {
			return err
		}
		if relPath == "." {
			return nil
		}
		dstPath := filepath.Join(dstDir, relPath)
		if d.IsDir() {
			return os.MkdirAll(dstPath, 0755)
		}
		data, err := e.embed.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			return err
		}
		return os.WriteFile(dstPath, data, 0644)
	})
}
