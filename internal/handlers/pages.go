package handlers

import (
	"fmt"
	"net/http"
	"os"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handlePages(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	siteID := h.getSiteID(r)

	switch r.Method {
	case "GET":
		h.handlePagesGET(w, r, siteID, idStr, user)
	case "POST":
		h.handlePagesPOST(w, r, siteID, user)
	case "PUT":
		h.handlePagesPUT(w, r, siteID, idStr, user)
	case "PATCH":
		h.handlePagesPATCH(w, r, siteID, idStr, user)
	case "DELETE":
		h.handlePagesDELETE(w, siteID, idStr, user)
	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) handlePagesGET(w http.ResponseWriter, r *http.Request, siteID int64, idStr string, user *models.User) {
	if idStr != "" {
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		page, err := h.db.GetPage(siteID, id)
		if err != nil {
			notFound(w, "Page")
			return
		}
		if !user.IsEditor() && page.Type == "page" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Editor access required"})
			return
		}
		cats, err := h.db.GetPageCategories(id)
		if err != nil {
			serverError(w, err)
			return
		}
		tags, err := h.db.GetPageTags(id)
		if err != nil {
			serverError(w, err)
			return
		}
		media, err := h.db.GetPageMedia(id)
		if err != nil {
			serverError(w, err)
			return
		}
		mediaIDs := make([]int64, len(media))
		for i, m := range media {
			mediaIDs[i] = m.ID
		}
		atts, err := h.db.ListPageAttachments(id)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"page":        page,
			"categories":  cats,
			"tags":        tags,
			"media_ids":   mediaIDs,
			"attachments": atts,
		})
		return
	}

	pageType := r.URL.Query().Get("type")
	status := r.URL.Query().Get("status")
	offset, limit := parsePagination(r, 50, 200)
	pages, err := h.db.ListPages(siteID, pageType, status, offset, limit)
	if err != nil {
		serverError(w, err)
		return
	}
	if !user.IsEditor() {
		var filtered []models.Page
		for _, p := range pages {
			if p.Type == "page" {
				continue
			}
			if user.IsContributor() && p.AuthorID != user.ID {
				continue
			}
			filtered = append(filtered, p)
		}
		pages = filtered
	}
	pageIDs := make([]int64, len(pages))
	for i := range pages {
		pageIDs[i] = pages[i].ID
	}
	catMap, err := h.db.GetPagesCategories(pageIDs)
	if err != nil {
		serverError(w, err)
		return
	}
	for i := range pages {
		pages[i].CategoryIDs = catMap[pages[i].ID]
	}
	writeJSON(w, http.StatusOK, map[string]any{"pages": pages})
}

func (h *Handler) publishAfterSave(w http.ResponseWriter, siteID int64, page *models.Page, user *models.User) bool {
	if page.Status != "published" {
		return true
	}
	payload := map[string]interface{}{
		"id": page.ID, "title": page.Title, "slug": page.Slug,
		"type": page.Type, "content": page.Content,
	}
	if h.plugins != nil {
		allow, msg, err := h.runPrePublishTriggers(payload, user)
		if err != nil {
			fx.Flogln(os.Stderr, "Publish trigger error: {}", err)
		}
		if !allow {
			fx.Flogln(os.Stderr, "Publish blocked by plugin: {}", msg)
			if msg == "" {
				msg = "Publish blocked by plugin"
			}
			writeJSON(w, http.StatusForbidden, map[string]string{"error": msg})
			return false
		}
	}
	if h.publisher != nil {
		if err := h.publisher.PublishSite(siteID); err != nil {
			fx.Flogln(os.Stderr, "Publish error: {}", err)
		}
	}
	if h.plugins != nil {
		h.runPostPublishTriggers(payload, user)
	}
	return true
}

func (h *Handler) handlePagesPOST(w http.ResponseWriter, r *http.Request, siteID int64, user *models.User) {
	var body struct {
		models.Page
		MediaIDs    []int64 `json:"media_ids"`
		CategoryIDs []int64 `json:"category_ids"`
		TagIDs      []int64 `json:"tag_ids"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	body.Page.SiteID = siteID
	body.Page.AuthorID = user.ID

	if body.Page.Type == "post" {
		if user.IsContributor() {
			body.Page.Status = "draft"
		}
	} else if body.Page.Type == "page" {
		if !requireEditor(w, user) {
			return
		}
		body.Page.AttributionProfileID = nil
	} else {
		if body.Page.Type == "popup" || body.Page.Type == "download" {
			body.Page.Type = "page"
		}
		if !requireEditor(w, user) {
			return
		}
	}

	if body.Page.Type == "blog" {
		if err := checkBlogUniqueness(h, siteID, 0); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
	}

	if body.Page.AttributionProfileID != nil && !user.IsEditor() {
		body.Page.AttributionProfileID = nil
	}

	h.ensureUserSetup(siteID, user)

	if body.Page.Status == "published" {
		content, err := h.runPrePublishFilters(body.Page.Content, user, map[string]interface{}{"site_id": siteID})
		if err != nil {
			fx.Flogln(os.Stderr, "Publish filter error: {}", err)
		} else {
			body.Page.Content = content
		}
	}

	created, err := h.db.CreatePage(&body.Page)
	if err != nil {
		serverError(w, err)
		return
	}
	if len(body.MediaIDs) > 0 {
		if err := h.db.SetPageMedia(created.ID, body.MediaIDs); err != nil {
			serverError(w, err)
			return
		}
	}
	if len(body.CategoryIDs) > 0 {
		if err := h.db.SetPageCategories(created.ID, body.CategoryIDs); err != nil {
			serverError(w, err)
			return
		}
	}
	if body.Page.Type == "post" && len(body.TagIDs) > 0 {
		if err := h.db.SetPageTags(created.ID, body.TagIDs); err != nil {
			serverError(w, err)
			return
		}
	}
	if !h.publishAfterSave(w, siteID, created, user) {
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"page": created})
}

func (h *Handler) handlePagesPUT(w http.ResponseWriter, r *http.Request, siteID int64, idStr string, user *models.User) {
	id, ok := parseID(w, idStr)
	if !ok {
		return
	}
	var body struct {
		models.Page
		MediaIDs    []int64 `json:"media_ids"`
		CategoryIDs []int64 `json:"category_ids"`
		TagIDs      []int64 `json:"tag_ids"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	body.Page.ID = id
	body.Page.SiteID = siteID

	existing, err := h.db.GetPage(siteID, id)
	if err != nil {
		notFound(w, "Page")
		return
	}

	if existing.Type == "page" && !user.IsEditor() {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Editor access required"})
		return
	}

	if existing.Type == "post" && !user.IsEditor() && existing.AuthorID != user.ID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "You can only edit your own posts"})
		return
	}

	if user.IsContributor() && existing.Status == "published" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Cannot edit published posts"})
		return
	}

	if body.Page.Type == "popup" || body.Page.Type == "download" {
		body.Page.Type = "page"
	}
	if body.Page.Type == "blog" {
		if err := checkBlogUniqueness(h, siteID, id); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
	}

	if !user.IsEditor() {
		body.Page.AuthorID = existing.AuthorID
		body.Page.AttributionProfileID = existing.AttributionProfileID
	}

	h.ensureUserSetup(siteID, user)

	if body.Status == "published" {
		content, err := h.runPrePublishFilters(body.Page.Content, user, map[string]interface{}{"site_id": siteID, "page_id": id})
		if err != nil {
			fx.Flogln(os.Stderr, "Publish filter error: {}", err)
		} else {
			body.Page.Content = content
		}
	}

	if err := h.db.UpdatePage(&body.Page); err != nil {
		serverError(w, err)
		return
	}
	if body.MediaIDs != nil {
		if err := h.db.SetPageMedia(id, body.MediaIDs); err != nil {
			serverError(w, err)
			return
		}
	}
	if body.CategoryIDs != nil {
		if err := h.db.SetPageCategories(id, body.CategoryIDs); err != nil {
			serverError(w, err)
			return
		}
	}
	if body.Type == "post" && body.TagIDs != nil {
		if err := h.db.SetPageTags(id, body.TagIDs); err != nil {
			serverError(w, err)
			return
		}
	}
	if !h.publishAfterSave(w, siteID, &body.Page, user) {
		return
	}
	writeOK(w)
}

func (h *Handler) handlePagesPATCH(w http.ResponseWriter, r *http.Request, siteID int64, idStr string, user *models.User) {
	id, ok := parseID(w, idStr)
	if !ok {
		return
	}
	var patchBody struct {
		Status string `json:"status"`
	}
	if !decodeJSON(w, r, &patchBody) {
		return
	}
	page, err := h.db.GetPage(siteID, id)
	if err != nil {
		notFound(w, "Page")
		return
	}
	if page.Type == "page" && !user.IsEditor() {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Editor access required"})
		return
	}
	if page.Type == "post" && !user.CanPublish() {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "You cannot publish posts"})
		return
	}
	if page.Type == "post" && user.IsAuthor() && page.AuthorID != user.ID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "You can only publish your own posts"})
		return
	}
	page.Status = patchBody.Status

	if patchBody.Status == "published" {
		content, err := h.runPrePublishFilters(page.Content, user, map[string]interface{}{"site_id": page.SiteID, "page_id": id})
		if err != nil {
			fx.Flogln(os.Stderr, "Publish filter error: {}", err)
		} else {
			page.Content = content
		}
	}

	if err := h.db.UpdatePage(page); err != nil {
		serverError(w, err)
		return
	}
	if !h.publishAfterSave(w, siteID, page, user) {
		return
	}
	writeOK(w)
}

func (h *Handler) handlePagesDELETE(w http.ResponseWriter, siteID int64, idStr string, user *models.User) {
	id, ok := parseID(w, idStr)
	if !ok {
		return
	}
	page, err := h.db.GetPage(siteID, id)
	if err != nil {
		notFound(w, "Page")
		return
	}
	if page.Type == "page" && !user.IsEditor() {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Editor access required"})
		return
	}
	if page.Type == "post" && !user.IsEditor() && page.AuthorID != user.ID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "You can only delete your own posts"})
		return
	}
	if page.Type == "post" && user.IsContributor() {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Contributors cannot delete posts"})
		return
	}

	pageSiteID := page.SiteID
	if err := h.db.DeletePage(id); err != nil {
		serverError(w, err)
		return
	}
	if h.publisher != nil {
		if err := h.publisher.PublishSite(pageSiteID); err != nil {
			fx.Flogln(os.Stderr, "Publish error after delete: {}", err)
		}
		if err := h.publisher.RemovePage(page); err != nil {
			fx.Flogln(os.Stderr, "RemovePage error: {}", err)
		}
	}
	writeOK(w)
}

func (h *Handler) ensureUserSetup(siteID int64, user *models.User) {
	if _, err := h.db.EnsurePersonalProfile(siteID, user.ID, user.DisplayName); err != nil {
		fx.Flogln(os.Stderr, "Error ensuring personal profile for user {}: {}", user.ID, err)
	}
	if user.IsContributor() {
		folderName := fmt.Sprintf("%s's Uploads", user.DisplayName)
		if folderName == "''s Uploads" {
			folderName = fmt.Sprintf("User %d's Uploads", user.ID)
		}
		if _, err := h.db.EnsureContributorFolder(siteID, user.ID, folderName); err != nil {
			fx.Flogln(os.Stderr, "Error ensuring contributor folder for user {}: {}", user.ID, err)
		}
	}
}

func checkBlogUniqueness(h *Handler, siteID, excludeID int64) error {
	existing, err := h.db.ListPages(siteID, "", "", 0, 0)
	if err != nil {
		return fmt.Errorf("checking blog uniqueness: %w", err)
	}
	for _, p := range existing {
		if p.ID != excludeID && (p.Type == "blog" || p.SidebarMode == "blog") {
			return fmt.Errorf("A blog page already exists. Only one blog page is allowed.")
		}
	}
	return nil
}
