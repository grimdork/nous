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
	if !requireAdmin(w, user) {
		return
	}
	siteID := h.getSiteID(r)

	switch r.Method {
	case "GET":
		if idStr != "" {
			id, _ := strconv.ParseInt(idStr, 10, 64)
			page, err := h.db.GetPage(id)
			if err != nil {
				notFound(w, "Page")
				return
			}
			cats, _ := h.db.GetPageCategories(id)
			tags, _ := h.db.GetPageTags(id)
			media, _ := h.db.GetPageMedia(id)
			mediaIDs := make([]int64, len(media))
			for i, m := range media {
				mediaIDs[i] = m.ID
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"page":       page,
				"categories": cats,
				"tags":       tags,
				"media_ids":  mediaIDs,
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

		if body.Page.Type == "popup" || body.Page.Type == "download" {
			body.Page.Type = "page"
		}
		if body.Page.Type == "blog" {
			if err := checkBlogUniqueness(h, siteID, 0); err != nil {
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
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
		if h.publisher != nil && created.Status == "published" {
			if err := h.publisher.PublishSite(siteID); err != nil {
				fx.Flogln(os.Stderr, "Publish error: {}", err)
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

		if body.Page.Type == "popup" || body.Page.Type == "download" {
			body.Page.Type = "page"
		}
		if body.Page.Type == "blog" {
			if err := checkBlogUniqueness(h, siteID, id); err != nil {
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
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
		if h.publisher != nil && body.Status == "published" {
			if err := h.publisher.PublishSite(siteID); err != nil {
				fx.Flogln(os.Stderr, "Publish error: {}", err)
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
		page, err := h.db.GetPage(id)
		if err != nil {
			notFound(w, "Page")
			return
		}
		page.Status = patchBody.Status
		if err := h.db.UpdatePage(page); err != nil {
			serverError(w, err)
			return
		}
		if h.publisher != nil && patchBody.Status == "published" {
			if err := h.publisher.PublishSite(siteID); err != nil {
				fx.Flogln(os.Stderr, "Publish error: {}", err)
			}
		}
		writeOK(w)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		page, err := h.db.GetPage(id)
		if err != nil {
			notFound(w, "Page")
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
