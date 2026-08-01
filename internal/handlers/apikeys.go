package handlers

import (
	"net/http"

	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handleAPIKeys(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if !requireEditor(w, user) {
		return
	}

	siteID := h.getSiteID(r)

	switch r.Method {
	case "GET":
		keys, err := h.db.ListAPIKeys(siteID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"keys": keys})

	case "POST":
		var body struct {
			Name string `json:"name"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.Name == "" {
			badRequest(w, "Name is required")
			return
		}
		key, secret, err := h.db.CreateAPIKey(user.ID, siteID, body.Name)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"key": key, "secret": secret})

	case "PUT":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		var body struct {
			Enabled bool `json:"enabled"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if err := h.db.ToggleAPIKey(siteID, id, body.Enabled); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.DeleteAPIKey(siteID, id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}
