package handlers

import (
	"net/http"
	"os"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handlePublish(w http.ResponseWriter, r *http.Request, user *models.User) {
	if !requireEditor(w, user) {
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
		fx.Flogln(os.Stderr, "Publish error: {}", err)
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "published"})
}
