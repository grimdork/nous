package handlers

import (
	"net/http"
	"strconv"

	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handlePageAttachments(w http.ResponseWriter, r *http.Request, _ string, user *models.User) {
	siteID := h.getSiteID(r)
	pageIDStr := r.URL.Query().Get("page_id")
	pageID, err := strconv.ParseInt(pageIDStr, 10, 64)
	if err != nil {
		badRequest(w, "page_id query parameter required")
		return
	}

	switch r.Method {
	case "GET":
		atts, err := h.db.ListPageAttachmentsForSite(siteID, pageID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"attachments": atts})

	case "PUT":
		if !requireEditor(w, user) {
			return
		}
		var body struct {
			Attachments []models.PageAttachment `json:"attachments"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if err := h.db.SetPageAttachmentsForSite(siteID, pageID, body.Attachments); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}
