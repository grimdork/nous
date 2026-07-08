package publisher

import (
	"encoding/json"
	"html/template"
	"io"
	"os"
	"sync"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
	"github.com/grimdork/nous/internal/plugin"
)

var themeCache sync.Map

type NavbarWithItems struct {
	models.Navbar
	Items []models.NavbarItem
}

type Publisher struct {
	db        *database.DB
	tmpl      templateEngine
	dir       string
	coreTheme *models.ThemeBundle
	plugins   *plugin.Engine
}

func (p *Publisher) SetPluginEngine(pe *plugin.Engine) {
	p.plugins = pe
}

type templateEngine interface {
	Render(w io.Writer, name string, data any) error
	ReadFile(name string) (string, error)
	Compose(names []string, layout string) (*template.Template, error)
}

func New(db *database.DB, tmpl templateEngine, dataDir string) *Publisher {
	p := &Publisher{
		db:   db,
		tmpl: tmpl,
		dir:  dataDir,
	}
	p.coreTheme = p.loadTheme("core")
	return p
}

func (p *Publisher) loadTheme(name string) *models.ThemeBundle {
	content, err := p.tmpl.ReadFile("themes/" + name + "/theme.json")
	if err != nil {
		return nil
	}
	var t models.ThemeBundle
	if err := json.Unmarshal([]byte(content), &t); err != nil {
		return nil
	}
	return &t
}

func (p *Publisher) getTheme(siteID int64) *models.ThemeBundle {
	site, err := p.db.GetSite(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading site {} for theme: {}", siteID, err)
		return p.coreTheme
	}
	if site == nil || site.Theme == "" || site.Theme == "core" {
		return p.coreTheme
	}
	if cached, ok := themeCache.Load(site.Theme); ok {
		return cached.(*models.ThemeBundle)
	}
	t := p.loadTheme(site.Theme)
	if t == nil {
		return p.coreTheme
	}
	themeCache.Store(site.Theme, t)
	return t
}

func (p *Publisher) themePath(theme *models.ThemeBundle, name string) string {
	return "themes/" + theme.Name + "/" + name
}

func (p *Publisher) renderComposed(w io.Writer, siteID int64, pageType string, data map[string]any) error {
	theme := p.getTheme(siteID)
	pt, ok := theme.PageTypes[pageType]
	if !ok {
		pt = theme.PageTypes["page"]
	}

	components := []string{
		p.themePath(theme, theme.Components["header"]),
		p.themePath(theme, pt.Body),
		p.themePath(theme, theme.Components["footer"]),
	}

	sidebarMode, _ := data["SidebarMode"].(string)
	if sidebarMode == "" {
		sidebarMode = "categories"
	}

	switch sidebarMode {
	case "blog":
		if cp, ok := theme.Components["sidebar-blog"]; ok {
			components = append(components, p.themePath(theme, cp))
		}
		data["HasSidebar"] = true
		data["ShowSidebarTabs"] = true
	case "attachments":
		if cp, ok := theme.Components["sidebar-attachments"]; ok {
			components = append(components, p.themePath(theme, cp))
		}
		data["HasSidebar"] = true
		data["ShowSidebarTabs"] = false
	default:
		if cp, ok := theme.Components["sidebar"]; ok {
			components = append(components, p.themePath(theme, cp))
		}
		data["HasSidebar"] = sidebarMode == "categories"
		data["ShowSidebarTabs"] = sidebarMode == "categories"
	}

	layout := `{{template "header" .}}{{template "body" .}}{{template "footer" .}}`

	tmpl, err := p.tmpl.Compose(components, layout)
	if err != nil {
		return err
	}
	return tmpl.ExecuteTemplate(w, "layout", data)
}
