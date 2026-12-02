package handlers

import (
	"net/http"
	"strconv"

	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handleNavbars(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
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
			nav, err := h.db.GetNavbar(siteID, id)
			if err != nil {
				notFound(w, "Navbar")
				return
			}
			items, err := h.db.ListNavbarItems(id)
			if err != nil {
				serverError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"navbar": nav, "items": items})
			return
		}
		navs, err := h.db.ListNavbars(siteID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"navbars": navs})

	case "POST":
		var body struct {
			Name           string `json:"name"`
			PageTypeFilter string `json:"page_type_filter"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		nav, err := h.db.CreateNavbar(body.Name, siteID, body.PageTypeFilter)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"navbar": nav})

	case "PUT":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		var body struct {
			Name           string `json:"name"`
			PageTypeFilter string `json:"page_type_filter"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if err := h.db.UpdateNavbar(siteID, id, body.Name, body.PageTypeFilter); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.DeleteNavbar(siteID, id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) handleNavbarItems(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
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
			item, err := h.db.GetNavbarItem(siteID, id)
			if err != nil {
				notFound(w, "Navbar item")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"item": item})
			return
		}
		navbarID, _ := strconv.ParseInt(r.URL.Query().Get("navbar_id"), 10, 64)
		if navbarID == 0 {
			badRequest(w, "navbar_id required")
			return
		}
		// Verify the navbar belongs to the current site
		if _, err := h.db.GetNavbar(siteID, navbarID); err != nil {
			notFound(w, "Navbar")
			return
		}
		items, err := h.db.ListNavbarItems(navbarID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})

	case "POST":
		var body struct {
			NavbarID  int64  `json:"navbar_id"`
			ParentID  *int64 `json:"parent_id"`
			Label     string `json:"label"`
			URL       string `json:"url"`
			PageID    *int64 `json:"page_id"`
			SortOrder int    `json:"sort_order"`
			Target    string `json:"target"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.Label == "" {
			badRequest(w, "Label is required")
			return
		}
		// Verify the navbar belongs to the current site
		if _, err := h.db.GetNavbar(siteID, body.NavbarID); err != nil {
			notFound(w, "Navbar")
			return
		}
		item := &models.NavbarItem{
			NavbarID:  body.NavbarID,
			ParentID:  body.ParentID,
			Label:     body.Label,
			URL:       body.URL,
			PageID:    body.PageID,
			SortOrder: body.SortOrder,
			Target:    body.Target,
		}
		created, err := h.db.CreateNavbarItem(item)
		if err != nil {
			serverError(w, err)
			return
		}
		h.triggerPublish(siteID)
		writeJSON(w, http.StatusCreated, map[string]any{"item": created})

	case "PUT":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		var body struct {
			ParentID  *int64 `json:"parent_id"`
			Label     string `json:"label"`
			URL       string `json:"url"`
			PageID    *int64 `json:"page_id"`
			SortOrder int    `json:"sort_order"`
			Target    string `json:"target"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		item, err := h.db.GetNavbarItem(siteID, id)
		if err != nil {
			notFound(w, "Navbar item")
			return
		}
		if body.Label != "" {
			item.Label = body.Label
		}
		if body.URL != "" {
			item.URL = body.URL
		}
		item.ParentID = body.ParentID
		item.PageID = body.PageID
		item.SortOrder = body.SortOrder
		item.Target = body.Target
		if err := h.db.UpdateNavbarItem(siteID, item); err != nil {
			serverError(w, err)
			return
		}
		h.triggerPublish(siteID)
		writeJSON(w, http.StatusOK, map[string]any{"item": item})

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.DeleteNavbarItem(siteID, id); err != nil {
			serverError(w, err)
			return
		}
		h.triggerPublish(siteID)
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}
