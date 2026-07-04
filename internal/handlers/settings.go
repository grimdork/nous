package handlers

import (
	"net/http"

	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handleSettings(w http.ResponseWriter, r *http.Request, user *models.User) {
	if !requireAdmin(w, user) {
		return
	}
	siteID := h.getSiteID(r)

	switch r.Method {
	case "GET":
		settings, err := h.db.GetAllSettings(siteID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"settings": settings})

	case "POST", "PUT":
		var body map[string]string
		if !decodeJSON(w, r, &body) {
			return
		}
		for key, value := range body {
			if err := h.db.SetSetting(siteID, key, value); err != nil {
				serverError(w, err)
				return
			}
		}
		h.triggerPublish(siteID)
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}
