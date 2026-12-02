package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) serveAdminAPI(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, h.cfg.AdminPath+"api/")
	parts := strings.Split(strings.Trim(path, "/"), "/")

	if len(parts) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Not found"})
		return
	}

	resource := parts[0]
	idStr := ""
	if len(parts) > 1 {
		idStr = parts[1]
	}

	user := getUserFromContext(r)
	if user != nil && !user.IsAdministrator() {
		siteID := h.getSiteID(r)
		allowed, err := h.db.UserCanAccessSite(user.ID, siteID)
		if err != nil {
			serverError(w, err)
			return
		}
		if !allowed {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Site access denied"})
			return
		}
	}

	switch resource {
	case "auth":
		h.auth.serveAPI(w, r)
	case "pages":
		h.handlePages(w, r, idStr, user)
	case "categories":
		h.handleCategories(w, r, idStr, user)
	case "tags":
		h.handleTags(w, r, idStr, user)
	case "media":
		h.handleMedia(w, r, idStr, user)
	case "folders":
		h.handleMediaFolders(w, r, idStr, user)
	case "settings":
		h.handleSettings(w, r, user)
	case "navbars":
		h.handleNavbars(w, r, idStr, user)
	case "navbar-items":
		h.handleNavbarItems(w, r, idStr, user)
	case "publish":
		h.handlePublish(w, r, user)
	case "export":
		h.handleExport(w, r, user)
	case "import":
		h.handleImport(w, r, user)
	case "galleries":
		h.handleGalleries(w, r, idStr, user)
	case "gallery-media":
		h.handleGalleryMedia(w, r, idStr, user)
	case "sites":
		if h.cfg.SingleSite {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Not found"})
			return
		}
		h.handleSites(w, r, idStr, user)
	case "themes":
		h.handleThemes(w, r, idStr, user)
	case "api-keys":
		h.handleAPIKeys(w, r, idStr, user)
	case "users":
		h.handleUsers(w, r, idStr, user)
	case "profiles":
		h.handleProfiles(w, r, idStr, user)
	case "plugins":
		h.handlePlugins(w, r, idStr, parts, user)
	case "page-attachments":
		h.handlePageAttachments(w, r, idStr, user)
	case "messages":
		h.handleMessages(w, r, idStr, user)
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Unknown resource: " + resource})
	}
}

func requireAdmin(w http.ResponseWriter, user *models.User) bool {
	if !user.IsAdministrator() {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Administrator access required"})
		return false
	}
	return true
}

func requireEditor(w http.ResponseWriter, user *models.User) bool {
	if !user.IsEditor() {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Editor access required"})
		return false
	}
	return true
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		badRequest(w, "Invalid JSON")
		return false
	}
	return true
}

func parseID(w http.ResponseWriter, idStr string) (int64, bool) {
	if idStr == "" {
		badRequest(w, "ID required")
		return 0, false
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
		return 0, false
	}
	return id, true
}

func parsePagination(r *http.Request, defaultLimit, maxLimit int) (offset, limit int) {
	offset, _ = strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	limit, _ = strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = defaultLimit
	}
	if maxLimit > 0 && limit > maxLimit {
		limit = maxLimit
	}
	return offset, limit
}

func serverError(w http.ResponseWriter, err error) {
	fx.Flogln(os.Stderr, "HTTP error: {}", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Internal server error"})
}

func writeOK(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func notFound(w http.ResponseWriter, entity string) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": entity + " not found"})
}

func methodNotAllowed(w http.ResponseWriter) {
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
}

func badRequest(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
}

func (h *Handler) triggerPublish(siteID int64) {
	if h.publisher != nil {
		if err := h.publisher.PublishSite(siteID); err != nil {
			fx.Flogln(os.Stderr, "Publish error: {}", err)
		}
	}
}

func (h *Handler) getSiteID(r *http.Request) int64 {
	if id := h.requestedSiteID(r); id > 0 {
		return id
	}

	user := getUserFromContext(r)
	if user == nil {
		return 1
	}

	sites, err := h.db.ListSites()
	if err != nil || len(sites) == 0 {
		return 1
	}

	for _, site := range sites {
		if user.IsAdministrator() {
			return site.ID
		}
		allowed, err := h.db.UserCanAccessSite(user.ID, site.ID)
		if err == nil && allowed {
			return site.ID
		}
	}
	return 0
}

func (h *Handler) requestedSiteID(r *http.Request) int64 {
	siteStr := r.URL.Query().Get("site_id")
	if siteStr == "" {
		return 0
	}
	id, err := strconv.ParseInt(siteStr, 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}
