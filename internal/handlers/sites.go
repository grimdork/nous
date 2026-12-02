package handlers

import (
	"net/http"

	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handleSites(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if !requireAdmin(w, user) {
		return
	}

	switch r.Method {
	case "GET":
		if idStr != "" {
			id, ok := parseID(w, idStr)
			if !ok {
				return
			}
			site, err := h.db.GetSite(id)
			if err != nil {
				notFound(w, "Site")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"site": site})
			return
		}
		sites, err := h.db.ListSites()
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"sites": sites})

	case "POST":
		var body struct {
			Name   string `json:"name"`
			Domain string `json:"domain"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.Name == "" {
			badRequest(w, "Name required")
			return
		}
		site, err := h.db.CreateSite(body.Name, body.Domain, user.ID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"site": site})

	case "PUT":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		var body struct {
			Name   string `json:"name"`
			Domain string `json:"domain"`
			Theme  string `json:"theme"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		themeChanged := false
		if body.Theme != "" {
			current, err := h.db.GetSite(id)
			if err == nil && current.Theme != body.Theme {
				themeChanged = true
				themeColorKeys := []string{
					"theme_color_primary", "theme_color_header_bg", "theme_color_header_text",
					"theme_color_bg", "theme_color_text", "theme_color_card_bg",
					"theme_color_border", "theme_color_muted", "theme_color_code_bg",
				}
				for _, k := range themeColorKeys {
					h.db.DeleteSetting(id, k)
				}
			}
		}
		if err := h.db.UpdateSite(id, body.Name, body.Domain, body.Theme); err != nil {
			serverError(w, err)
			return
		}
		if themeChanged {
			h.triggerPublish(id)
		}
		writeOK(w)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.DeleteSite(id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}
