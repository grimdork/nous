package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/models"
)

type themeInfo struct {
	Name             string            `json:"name"`
	Title            string            `json:"title"`
	Version          string            `json:"version"`
	Author           string            `json:"author"`
	Description      string            `json:"description"`
	IsStock          bool              `json:"is_stock"`
	EnabledPageTypes string            `json:"enabled_page_types"`
	DefaultColors    map[string]string `json:"default_colors"`
}

func readThemeJSON(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func (h *Handler) handleThemes(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if !requireAdmin(w, user) {
		return
	}
	switch r.Method {
	case "GET":
		if idStr == "export" {
			h.exportTheme(w, r)
			return
		}
		if idStr == "files" {
			h.handleThemeFiles(w, r)
			return
		}
		if idStr != "" {
			safeName, err := safeThemeName(idStr)
			if err != nil {
				badRequest(w, "Invalid theme name")
				return
			}
			h.getTheme(w, r, safeName)
			return
		}
		h.listThemes(w, r)
	case "POST":
		if idStr == "import" {
			h.importTheme(w, r)
			return
		}
		if idStr == "files" {
			h.handleThemeFiles(w, r)
			return
		}
		h.createTheme(w, r)
	case "PUT":
		if idStr == "files" {
			h.handleThemeFiles(w, r)
			return
		}
		if idStr == "" {
			badRequest(w, "Theme name required")
			return
		}
		h.updateTheme(w, r, idStr)
	case "DELETE":
		if idStr == "files" {
			h.handleThemeFiles(w, r)
			return
		}
		if idStr == "" {
			badRequest(w, "Theme name required")
			return
		}
		h.deleteTheme(w, r, idStr)
	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) listThemes(w http.ResponseWriter, r *http.Request) {
	stockSet := make(map[string]bool)
	var themes []themeInfo

	// Embedded stock themes
	for _, name := range h.tmpl.ListEmbeddedThemes() {
		info := themeInfo{
			Name:             name,
			IsStock:          true,
			EnabledPageTypes: "page,post,gallery",
			DefaultColors:    map[string]string{},
		}
		content, err := h.tmpl.ReadFile("themes/" + name + "/theme.json")
		if err == nil {
			var tj struct {
				Title            string            `json:"title"`
				Version          string            `json:"version"`
				Author           string            `json:"author"`
				Description      string            `json:"description"`
				DefaultColors    map[string]string `json:"default_colors"`
				EnabledPageTypes string            `json:"enabled_page_types"`
			}
			if err := json.Unmarshal([]byte(content), &tj); err != nil {
				fx.Flogln(os.Stderr, "Parsing stock theme.json for {}: {}", name, err)
			}
			if tj.Title != "" {
				info.Title = tj.Title
			}
			if tj.Version != "" {
				info.Version = tj.Version
			}
			info.Author = tj.Author
			info.Description = tj.Description
			if tj.DefaultColors != nil {
				info.DefaultColors = tj.DefaultColors
			}
			if tj.EnabledPageTypes != "" {
				info.EnabledPageTypes = tj.EnabledPageTypes
			}
		}
		stockSet[name] = true
		themes = append(themes, info)
	}

	// On-disk user themes
	themeDir := filepath.Join(h.cfg.DataDir, "themes")
	entries, err := os.ReadDir(themeDir)
	if err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			name := entry.Name()
			if stockSet[name] {
				continue
			}
			tjPath := filepath.Join(themeDir, name, "theme.json")
			tj, err := readThemeJSON(tjPath)
			if err != nil {
				continue
			}
			info := themeInfo{
				Name:          name,
				Title:         strVal(tj["title"], name),
				Version:       strVal(tj["version"], "1.0.0"),
				Author:        strVal(tj["author"], ""),
				Description:   strVal(tj["description"], ""),
				DefaultColors: map[string]string{},
			}
			if dc, ok := tj["default_colors"].(map[string]any); ok {
				for k, v := range dc {
					if s, ok := v.(string); ok {
						info.DefaultColors[k] = s
					}
				}
			}
			if ept, ok := tj["enabled_page_types"].(string); ok && ept != "" {
				info.EnabledPageTypes = ept
			} else {
				if pt, ok := tj["page_types"].(map[string]any); ok {
					var types []string
					for k := range pt {
						types = append(types, k)
					}
					sort.Strings(types)
					info.EnabledPageTypes = strings.Join(types, ",")
				}
			}
			themes = append(themes, info)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"themes": themes})
}

func strVal(v any, fallback string) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fallback
}

func (h *Handler) getTheme(w http.ResponseWriter, r *http.Request, name string) {
	// Try on-disk first, then embedded
	themeDir := filepath.Join(h.cfg.DataDir, "themes", name)
	tjPath := filepath.Join(themeDir, "theme.json")
	tj, err := readThemeJSON(tjPath)
	if err != nil {
		content, err := h.tmpl.ReadFile("themes/" + name + "/theme.json")
		if err != nil {
			notFound(w, "Theme")
			return
		}
		var info themeInfo
		if err := json.Unmarshal([]byte(content), &info); err != nil {
			serverError(w, err)
			return
		}
		info.IsStock = true
		writeJSON(w, http.StatusOK, map[string]any{"theme": info})
		return
	}
	info := themeInfo{
		Name:    name,
		Title:   strVal(tj["title"], name),
		Version: strVal(tj["version"], "1.0.0"),
		Author:  strVal(tj["author"], ""),
	}
	writeJSON(w, http.StatusOK, map[string]any{"theme": info})
}

func (h *Handler) createTheme(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name   string `json:"name"`
		Title  string `json:"title"`
		Source string `json:"source"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		badRequest(w, "Theme name is required")
		return
	}
	for _, r := range body.Name {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-') {
			badRequest(w, "Theme name must be alphanumeric with hyphens only")
			return
		}
	}

	if h.tmpl.IsStockTheme(body.Name) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "A stock theme with this name already exists"})
		return
	}

	source := body.Source
	if source == "" {
		source = "core"
	}

	if !h.tmpl.IsStockTheme(source) {
		badRequest(w, "Can only fork from a stock theme")
		return
	}

	themeDir := filepath.Join(h.cfg.DataDir, "themes", body.Name)
	if _, err := os.Stat(themeDir); err == nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Theme directory already exists"})
		return
	}

	if err := h.tmpl.CopyEmbeddedTheme(source, themeDir); err != nil {
		fx.Flogln(os.Stderr, "Error copying source theme: {}", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to copy theme files"})
		return
	}

	tjPath := filepath.Join(themeDir, "theme.json")
	tj, err := readThemeJSON(tjPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to read theme.json"})
		return
	}

	tj["name"] = body.Name
	if body.Title != "" {
		tj["title"] = body.Title
	} else {
		tj["title"] = body.Name
	}
	tj["author"] = ""

	updated, err := json.MarshalIndent(tj, "", "  ")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to encode theme.json"})
		return
	}
	if err := os.WriteFile(tjPath, updated, 0644); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to write theme.json"})
		return
	}

	info := themeInfo{
		Name:    body.Name,
		Title:   strVal(tj["title"], body.Name),
		Version: strVal(tj["version"], "1.0.0"),
		Author:  "",
	}
	writeJSON(w, http.StatusCreated, map[string]any{"theme": info})
}

func (h *Handler) updateTheme(w http.ResponseWriter, r *http.Request, name string) {
	if h.tmpl.IsStockTheme(name) {
		badRequest(w, "Cannot edit stock theme")
		return
	}

	themeDir := filepath.Join(h.cfg.DataDir, "themes", name)
	tjPath := filepath.Join(themeDir, "theme.json")
	tj, err := readThemeJSON(tjPath)
	if err != nil {
		notFound(w, "Theme")
		return
	}

	var body struct {
		Title            string `json:"title"`
		Description      string `json:"description"`
		EnabledPageTypes string `json:"enabled_page_types"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	if body.Title != "" {
		tj["title"] = body.Title
	}
	if body.Description != "" {
		tj["description"] = body.Description
	}
	if body.EnabledPageTypes != "" {
		tj["enabled_page_types"] = body.EnabledPageTypes
		// Filter page_types to only enabled types
		enabledTypes := strings.Split(body.EnabledPageTypes, ",")
		typeMap := make(map[string]bool)
		for _, pt := range enabledTypes {
			typeMap[strings.TrimSpace(pt)] = true
		}
		corePT := map[string]map[string]any{
			"page":              {"body": "page/body.gohtml"},
			"post":              {"body": "post/body.gohtml"},
			"gallery":           {"body": "gallery/body.gohtml"},
			"gallery_grid":      {"body": "gallery/grid.gohtml"},
			"gallery_masonry":   {"body": "gallery/masonry.gohtml"},
			"gallery_slideshow": {"body": "gallery/slideshow.gohtml"},
			"category":          {"body": "category/body.gohtml"},
		}
		pageTypes := make(map[string]any)
		for _, pt := range enabledTypes {
			pt = strings.TrimSpace(pt)
			if def, ok := corePT[pt]; ok {
				pageTypes[pt] = def
			}
		}
		tj["page_types"] = pageTypes
	}

	updated, err := json.MarshalIndent(tj, "", "  ")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to encode theme.json"})
		return
	}
	if err := os.WriteFile(tjPath, updated, 0644); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to write theme.json"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"theme": map[string]string{
		"name":  name,
		"title": strVal(tj["title"], name),
	}})
}

func (h *Handler) deleteTheme(w http.ResponseWriter, r *http.Request, name string) {
	if h.tmpl.IsStockTheme(name) {
		badRequest(w, "Cannot delete stock theme")
		return
	}

	themeDir := filepath.Join(h.cfg.DataDir, "themes", name)
	if _, err := os.Stat(themeDir); os.IsNotExist(err) {
		notFound(w, "Theme")
		return
	}

	inUse, err := h.db.ThemeInUse(name)
	if err != nil {
		serverError(w, err)
		return
	}
	if inUse {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Theme is in use by one or more sites"})
		return
	}

	if err := os.RemoveAll(themeDir); err != nil {
		fx.Flogln(os.Stderr, "Error removing theme directory: {}", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to remove theme directory"})
		return
	}

	writeOK(w)
}
