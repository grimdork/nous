package handlers

import (
	"net/http"
	"strconv"

	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handleGalleries(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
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
			g, err := h.db.GetGallery(siteID, id)
			if err != nil {
				notFound(w, "Gallery")
				return
			}
			cats, err := h.db.ListGalleryCategories(id)
			if err != nil {
				serverError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"gallery": g, "categories": cats})
			return
		}
		galleries, err := h.db.ListGalleries(siteID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"galleries": galleries})

	case "POST":
		var body struct {
			Title           string `json:"title"`
			Slug            string `json:"slug"`
			Description     string `json:"description"`
			CommentsEnabled bool   `json:"comments_enabled"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.Title == "" {
			badRequest(w, "Title is required")
			return
		}
		g := &models.Gallery{
			SiteID:          siteID,
			Title:           body.Title,
			Slug:            body.Slug,
			Description:     body.Description,
			CommentsEnabled: body.CommentsEnabled,
		}
		created, err := h.db.CreateGallery(g)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"gallery": created})
		h.triggerPublish(siteID)

	case "PUT":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		g, err := h.db.GetGallery(siteID, id)
		if err != nil {
			notFound(w, "Gallery")
			return
		}
		var body struct {
			Title           string `json:"title"`
			Slug            string `json:"slug"`
			Description     string `json:"description"`
			ThumbnailID     *int64 `json:"thumbnail_id"`
			CommentsEnabled *bool  `json:"comments_enabled"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.Title != "" {
			g.Title = body.Title
		}
		if body.Slug != "" {
			g.Slug = body.Slug
		}
		g.Description = body.Description
		g.ThumbnailID = body.ThumbnailID
		if body.CommentsEnabled != nil {
			g.CommentsEnabled = *body.CommentsEnabled
		}
		if err := h.db.UpdateGallery(siteID, g); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)
		h.triggerPublish(siteID)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.DeleteGallery(siteID, id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)
		h.triggerPublish(siteID)

	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) handleGalleryMedia(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if !requireEditor(w, user) {
		return
	}
	siteID := h.getSiteID(r)
	switch r.Method {
	case "GET":
		galleryID, _ := strconv.ParseInt(r.URL.Query().Get("gallery_id"), 10, 64)
		if galleryID == 0 {
			badRequest(w, "gallery_id required")
			return
		}
		if _, err := h.db.GetGallery(siteID, galleryID); err != nil {
			notFound(w, "Gallery")
			return
		}
		var categoryID *int64
		if cid := r.URL.Query().Get("category_id"); cid != "" {
			if v, err := strconv.ParseInt(cid, 10, 64); err == nil && v > 0 {
				categoryID = &v
			}
		}
		items, err := h.db.ListGalleryMedia(galleryID, categoryID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"media": items})

	case "POST":
		mediaID, _ := strconv.ParseInt(r.URL.Query().Get("media_id"), 10, 64)
		galleryID, _ := strconv.ParseInt(r.URL.Query().Get("gallery_id"), 10, 64)
		var body struct {
			GalleryID  int64  `json:"gallery_id"`
			CategoryID *int64 `json:"category_id"`
			MediaID    int64  `json:"media_id"`
			SortOrder  int    `json:"sort_order"`
			Caption    string `json:"caption"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		gid := body.GalleryID
		if gid == 0 {
			gid = galleryID
		}
		mid := body.MediaID
		if mid == 0 {
			mid = mediaID
		}
		if gid == 0 || mid == 0 {
			badRequest(w, "gallery_id and media_id required")
			return
		}
		if _, err := h.db.GetGallery(siteID, gid); err != nil {
			notFound(w, "Gallery")
			return
		}
		if _, err := h.db.GetMediaForSite(siteID, mid); err != nil {
			notFound(w, "Media")
			return
		}
		if body.CategoryID != nil {
			var categoryCount int
			if err := h.db.QueryRowQ("SELECT COUNT(*) FROM gallery_categories WHERE id = ? AND gallery_id = ?", *body.CategoryID, gid).Scan(&categoryCount); err != nil || categoryCount == 0 {
				notFound(w, "Gallery category")
				return
			}
		}
		gm := &models.GalleryMedia{
			GalleryID:  gid,
			CategoryID: body.CategoryID,
			MediaID:    mid,
			SortOrder:  body.SortOrder,
			Caption:    body.Caption,
		}
		created, err := h.db.AddGalleryMedia(gm)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"media": created})
		h.triggerPublish(siteID)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.RemoveGalleryMedia(siteID, id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)
		h.triggerPublish(siteID)

	default:
		methodNotAllowed(w)
	}
}
