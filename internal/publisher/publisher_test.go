package publisher

import (
	"bytes"
	"html/template"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

// mockTemplateEngine implements templateEngine for testing.
type mockTemplateEngine struct {
	files map[string]string
}

func newMockEngine() *mockTemplateEngine {
	themeJSON := `{
		"name": "core",
		"title": "Core Theme",
		"components": {
			"header": "header.gohtml",
			"footer": "footer.gohtml"
		},
		"css": ["main.css"],
		"page_types": {
			"page": {"body": "page.gohtml"},
			"post": {"body": "post.gohtml", "sidebar": "sidebar-blog"},
			"blog": {"body": "blog.gohtml"},
			"gallery": {"body": "gallery.gohtml"},
			"download": {"body": "download.gohtml"},
			"popup": {"body": "popup.gohtml"},
			"categories": {"body": "categories.gohtml"},
			"gallery_grid": {"body": "gallery/grid.gohtml"},
			"gallery_masonry": {"body": "gallery/masonry.gohtml"},
			"gallery_slideshow": {"body": "gallery/slideshow.gohtml"},
			"category": {"body": "category.gohtml"}
		}
	}`
	return &mockTemplateEngine{
		files: map[string]string{
			"themes/core/theme.json":               themeJSON,
			"themes/core/header.gohtml":            `{{define "header"}}<h1>Header</h1>{{end}}`,
			"themes/core/footer.gohtml":            `{{define "footer"}}<p>Footer</p>{{end}}`,
			"themes/core/page.gohtml":              `{{define "body"}}<div>{{.Content}}</div>{{end}}`,
			"themes/core/post.gohtml":              `{{define "body"}}<article>{{.Content}}</article>{{end}}`,
			"themes/core/blog.gohtml":              `{{define "body"}}<section>{{range .Posts}}<div>{{.Title}}</div>{{end}}</section>{{end}}`,
			"themes/core/gallery.gohtml":           `{{define "body"}}<div class="gallery">{{.Content}}</div>{{end}}`,
			"themes/core/download.gohtml":          `{{define "body"}}<a>{{.Content}}</a>{{end}}`,
			"themes/core/popup.gohtml":             `{{define "body"}}<div class="popup">{{.Content}}</div>{{end}}`,
			"themes/core/categories.gohtml":        `{{define "body"}}<ul>{{.Content}}</ul>{{end}}`,
			"themes/core/gallery/grid.gohtml":      `{{define "body"}}<div class="grid">{{.Content}}</div>{{end}}`,
			"themes/core/gallery/masonry.gohtml":   `{{define "body"}}<div class="masonry">{{.Content}}</div>{{end}}`,
			"themes/core/gallery/slideshow.gohtml": `{{define "body"}}<div class="slideshow">{{.Content}}</div>{{end}}`,
			"themes/core/category.gohtml":          `{{define "body"}}<div>{{.Content}}</div>{{end}}`,
			"themes/core/sidebar.gohtml":           `{{define "sidebar"}}<aside>Sidebar</aside>{{end}}`,
			"themes/core/sidebar-blog.gohtml":      `{{define "sidebar-blog"}}<aside>Blog Sidebar</aside>{{end}}`,
			"themes/core/main.css":                 `body { margin: 0; }`,
		},
	}
}

func (m *mockTemplateEngine) Render(w io.Writer, name string, data any) error {
	content, ok := m.files[name]
	if !ok {
		return io.ErrUnexpectedEOF
	}
	tmpl, err := template.New(name).Parse(content)
	if err != nil {
		return err
	}
	return tmpl.Execute(w, data)
}

func (m *mockTemplateEngine) ReadFile(name string) (string, error) {
	content, ok := m.files[name]
	if !ok {
		return "", os.ErrNotExist
	}
	return content, nil
}

func (m *mockTemplateEngine) Compose(names []string, layout string) (*template.Template, error) {
	var combined strings.Builder
	for _, name := range names {
		content, ok := m.files[name]
		if !ok {
			continue
		}
		combined.WriteString(content)
		combined.WriteString("\n")
	}
	combined.WriteString(`{{define "layout"}}` + layout + `{{end}}`)
	return template.New("").Parse(combined.String())
}

func newTestPublisher(t *testing.T, db *database.DB) *Publisher {
	t.Helper()
	dir := t.TempDir()
	tmpl := newMockEngine()
	p := New(db, tmpl, dir)
	if p.coreTheme == nil {
		t.Fatal("core theme should have been loaded")
	}
	return p
}

func TestNewPublisherLoadsCoreTheme(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}

	p := newTestPublisher(t, db)
	if p.coreTheme == nil {
		t.Fatal("expected core theme to be loaded")
	}
	if p.coreTheme.Name != "core" {
		t.Fatalf("expected 'core', got %s", p.coreTheme.Name)
	}
}

func TestGetThemeWithNoSite(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}

	p := newTestPublisher(t, db)
	theme := p.getTheme(999)
	if theme.Name != "core" {
		t.Fatalf("expected fallback to core theme, got %s", theme.Name)
	}
}

func TestGetThemeWithCoreSite(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}

	user, _ := db.CreateUser("admin@test.com", "hash", "Admin", "admin")
	site, _ := db.CreateSite("Test", "example.com", user.ID)
	p := newTestPublisher(t, db)

	theme := p.getTheme(site.ID)
	if theme == nil {
		t.Fatal("expected a theme")
	}
}

func TestGetThemeWithCustomTheme(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}

	user, _ := db.CreateUser("admin@test.com", "hash", "Admin", "admin")
	site, _ := db.CreateSite("Test", "example.com", user.ID)
	p := newTestPublisher(t, db)

	p.coreTheme = nil
	p.db.UpdateSite(site.ID, site.Name, site.Domain, "nonexistent")
	theme := p.getTheme(site.ID)
	if theme != nil {
		t.Fatal("expected nil for nonexistent theme when core is also nil")
	}
}

func TestThemePath(t *testing.T) {
	p := &Publisher{}
	theme := &models.ThemeBundle{Name: "my-theme"}
	path := p.themePath(theme, "page.gohtml")
	expected := "themes/my-theme/page.gohtml"
	if path != expected {
		t.Fatalf("expected %s, got %s", expected, path)
	}
}

func TestLoadThemeNonexistent(t *testing.T) {
	tmpl := newMockEngine()
	p := &Publisher{tmpl: tmpl}
	theme := p.loadTheme("nonexistent")
	if theme != nil {
		t.Fatal("expected nil for nonexistent theme")
	}
}

func TestRenderComposed(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.RunMigrations(); err != nil {
		t.Fatal(err)
	}

	user, _ := db.CreateUser("admin@test.com", "hash", "Admin", "admin")
	site, _ := db.CreateSite("Test", "example.com", user.ID)
	p := newTestPublisher(t, db)

	var buf bytes.Buffer
	err = p.renderComposed(&buf, site.ID, "page", map[string]any{"Content": "Hello World"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Hello World") {
		t.Fatalf("expected Hello World in rendered output, got %s", buf.String())
	}
}
