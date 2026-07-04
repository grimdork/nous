package handlers

import (
	"log"
	"net/http"

	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handlePublish(w http.ResponseWriter, r *http.Request, user *models.User) {
	if !requireAdmin(w, user) {
		return
	}
	if r.Method != "POST" {
		methodNotAllowed(w)
		return
	}

	if h.publisher == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Publisher not configured"})
		return
	}

	siteID := h.getSiteID(r)
	if err := h.publisher.PublishSite(siteID); err != nil {
		log.Printf("Publish error: %s", err)
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "published"})
}
