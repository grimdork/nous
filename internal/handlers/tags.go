package handlers

import (
	"net/http"

	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handleTags(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if !requireEditor(w, user) {
		return
	}
	siteID := h.getSiteID(r)

	switch r.Method {
	case "GET":
		if idStr != "" {
			id, ok := parseID(w, idStr)
			if !ok {
				return
			}
			tag, err := h.db.GetTagForSite(siteID, id)
			if err != nil {
				notFound(w, "Tag")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"tag": tag})
			return
		}
		tags, err := h.db.ListTags(siteID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"tags": tags})

	case "POST":
		var t models.Tag
		if !decodeJSON(w, r, &t) {
			return
		}
		if t.Slug == "" {
			t.Slug = models.Slugify(t.Name)
		}
		created, err := h.db.CreateTag(t.Name, t.Slug, siteID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"tag": created})

	case "PUT":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		var t models.Tag
		if !decodeJSON(w, r, &t) {
			return
		}
		if t.Slug == "" {
			t.Slug = models.Slugify(t.Name)
		}
		if err := h.db.UpdateTag(id, t.Name, t.Slug); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.DeleteTag(id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}
