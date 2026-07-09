package handlers

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handlePages(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	siteID := h.getSiteID(r)

	switch r.Method {
	case "GET":
		if idStr != "" {
			id, _ := strconv.ParseInt(idStr, 10, 64)
			page, err := h.db.GetPage(siteID, id)
			if err != nil {
				notFound(w, "Page")
				return
			}
			if !user.IsEditor() && page.Type == "page" {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "Editor access required"})
				return
			}
			cats, _ := h.db.GetPageCategories(id)
			tags, _ := h.db.GetPageTags(id)
			media, _ := h.db.GetPageMedia(id)
			mediaIDs := make([]int64, len(media))
			for i, m := range media {
				mediaIDs[i] = m.ID
			}
			atts, _ := h.db.ListPageAttachments(id)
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
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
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
		catMap, _ := h.db.GetPagesCategories(pageIDs)
		for i := range pages {
			pages[i].CategoryIDs = catMap[pages[i].ID]
		}
		writeJSON(w, http.StatusOK, map[string]any{"pages": pages})

	case "POST":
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
		if created.Status == "published" {
			if h.plugins != nil {
				allow, msg, err := h.runPrePublishTriggers(map[string]interface{}{
					"id": created.ID, "title": created.Title, "slug": created.Slug,
					"type": created.Type, "content": created.Content,
				}, user)
				if err != nil {
					fx.Flogln(os.Stderr, "Publish trigger error: {}", err)
				}
				if !allow {
					fx.Flogln(os.Stderr, "Publish blocked by plugin: {}", msg)
				}
			}
			if h.publisher != nil {
				if err := h.publisher.PublishSite(siteID); err != nil {
					fx.Flogln(os.Stderr, "Publish error: {}", err)
				}
			}
			if h.plugins != nil {
				h.runPostPublishTriggers(map[string]interface{}{
					"id": created.ID, "title": created.Title, "slug": created.Slug,
					"type": created.Type, "content": created.Content,
				}, user)
			}
		}
		writeJSON(w, http.StatusCreated, map[string]any{"page": created})

	case "PUT":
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
		if body.Status == "published" {
			if h.plugins != nil {
				allow, msg, err := h.runPrePublishTriggers(map[string]interface{}{
					"id": id, "title": body.Page.Title, "slug": body.Page.Slug,
					"type": body.Page.Type, "content": body.Page.Content,
				}, user)
				if err != nil {
					fx.Flogln(os.Stderr, "Publish trigger error: {}", err)
				}
				if !allow {
					fx.Flogln(os.Stderr, "Publish blocked by plugin: {}", msg)
				}
			}
			if h.publisher != nil {
				if err := h.publisher.PublishSite(siteID); err != nil {
					fx.Flogln(os.Stderr, "Publish error: {}", err)
				}
			}
			if h.plugins != nil {
				h.runPostPublishTriggers(map[string]interface{}{
					"id": id, "title": body.Page.Title, "slug": body.Page.Slug,
					"type": body.Page.Type, "content": body.Page.Content,
				}, user)
			}
		}
		writeOK(w)

	case "PATCH":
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

		if patchBody.Status == "published" {
			if h.plugins != nil {
				allow, msg, err := h.runPrePublishTriggers(map[string]interface{}{
					"id": id, "title": page.Title, "slug": page.Slug,
					"type": page.Type, "content": page.Content,
				}, user)
				if err != nil {
					fx.Flogln(os.Stderr, "Publish trigger error: {}", err)
				}
				if !allow {
					fx.Flogln(os.Stderr, "Publish blocked by plugin: {}", msg)
				}
			}
			if h.publisher != nil {
				if err := h.publisher.PublishSite(siteID); err != nil {
					fx.Flogln(os.Stderr, "Publish error: {}", err)
				}
			}
			if h.plugins != nil {
				h.runPostPublishTriggers(map[string]interface{}{
					"id": id, "title": page.Title, "slug": page.Slug,
					"type": page.Type, "content": page.Content,
				}, user)
			}
		}
		writeOK(w)

	case "DELETE":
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

		siteID := page.SiteID
		if err := h.db.DeletePage(id); err != nil {
			serverError(w, err)
			return
		}
		if h.publisher != nil {
			if err := h.publisher.PublishSite(siteID); err != nil {
				fx.Flogln(os.Stderr, "Publish error after delete: {}", err)
			}
			if err := h.publisher.RemovePage(page); err != nil {
				fx.Flogln(os.Stderr, "RemovePage error: {}", err)
			}
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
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
		return nil
	}
	for _, p := range existing {
		if p.ID != excludeID && (p.Type == "blog" || p.SidebarMode == "blog") {
			return fmt.Errorf("A blog page already exists. Only one blog page is allowed.")
		}
	}
	return nil
}
