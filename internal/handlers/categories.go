package handlers

import (
	"net/http"

	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handleCategories(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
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
			cat, err := h.db.GetCategory(siteID, id)
			if err != nil {
				notFound(w, "Category")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"category": cat})
			return
		}
		cats, err := h.db.ListCategories(siteID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"categories": cats})

	case "POST":
		var c models.Category
		if !decodeJSON(w, r, &c) {
			return
		}
		created, err := h.db.CreateCategory(c.Name, c.Slug, c.Description, siteID, c.ParentID, c.SortOrder)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"category": created})

	case "PUT":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		var c models.Category
		if !decodeJSON(w, r, &c) {
			return
		}
		if err := h.db.UpdateCategory(siteID, id, c.Name, c.Slug, c.Description, c.ParentID, c.SortOrder); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	case "PATCH":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		var reorderBody struct {
			SortOrder int `json:"sort_order"`
		}
		if !decodeJSON(w, r, &reorderBody) {
			return
		}
		if err := h.db.UpdateCategorySortOrder(siteID, id, reorderBody.SortOrder); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.DeleteCategory(siteID, id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}
