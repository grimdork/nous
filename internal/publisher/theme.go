package publisher

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/grimdork/climate/fx"
)

func (p *Publisher) publishCSS(siteID int64) error {
	outDir := filepath.Join(p.dir, "sites", fmt.Sprint(siteID), "public")
	theme := p.getTheme(siteID)
	published := make(map[string]bool)
	for _, name := range theme.CSS {
		content, err := p.tmpl.ReadFile("themes/" + theme.Name + "/" + name)
		if err != nil {
			continue
		}
		if err := os.WriteFile(filepath.Join(outDir, name), []byte(content), 0644); err != nil {
			return fmt.Errorf("writing %s: %w", name, err)
		}
		published[name] = true
	}
	// Publish shared content layout CSS
	if content, err := p.tmpl.ReadFile("themes/shared/content.css"); err == nil {
		if err := os.WriteFile(filepath.Join(outDir, "content.css"), []byte(content), 0644); err != nil {
			return fmt.Errorf("writing content.css: %w", err)
		}
		published["content.css"] = true
	}

	known := []string{"main.css", "page.css", "post.css", "blog.css", "gallery.css", "category.css", "content.css"}
	for _, name := range known {
		if !published[name] {
			os.Remove(filepath.Join(outDir, name))
		}
	}
	return nil
}

func (p *Publisher) publishTheme(siteID int64) error {
	settings, err := p.db.GetAllSettings(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading settings for site {} theme: {}", siteID, err)
	}

	var vars strings.Builder
	vars.WriteString(":root {\n")

	themeKeys := []struct {
		setting string
		varname string
		defval  string
	}{
		{"theme_color_primary", "--color-primary", "#1976d2"},
		{"theme_color_header_bg", "--color-header-bg", "#1a1a2e"},
		{"theme_color_header_text", "--color-header-text", "#fff"},
		{"theme_color_bg", "--color-bg", "#fafafa"},
		{"theme_color_text", "--color-text", "#333"},
		{"theme_color_card_bg", "--color-card-bg", "#fff"},
		{"theme_color_border", "--color-border", "#ddd"},
		{"theme_color_muted", "--color-muted", "#888"},
		{"theme_color_code_bg", "--color-code-bg", "#f5f5f5"},
	}

	hasAny := false

	for _, tk := range themeKeys {
		val, ok := settings[tk.setting]
		if !ok || val == "" {
			continue
		}
		hasAny = true
		vars.WriteString(fmt.Sprintf("  %s: %s;\n", tk.varname, val))
	}

	if !hasAny {
		outDir := filepath.Join(p.dir, "sites", fmt.Sprint(siteID), "public")
		os.Remove(filepath.Join(outDir, "theme.css"))
		os.Remove(filepath.Join(outDir, "_admin", "static", "theme.css"))
		return nil
	}

	vars.WriteString("}\n")

	content := vars.String()

	outDir := filepath.Join(p.dir, "sites", fmt.Sprint(siteID), "public")
	if err := os.WriteFile(filepath.Join(outDir, "theme.css"), []byte(content), 0644); err != nil {
		return fmt.Errorf("writing theme.css: %w", err)
	}

	adminDir := filepath.Join(outDir, "_admin", "static")
	if err := os.MkdirAll(adminDir, 0755); err != nil {
		return fmt.Errorf("creating admin static directory: %w", err)
	}
	if err := os.WriteFile(filepath.Join(adminDir, "theme.css"), []byte(content), 0644); err != nil {
		return fmt.Errorf("writing admin theme.css: %w", err)
	}

	return nil
}
