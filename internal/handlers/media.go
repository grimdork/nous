package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/grimdork/nous/internal/media"
	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handleMedia(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if !requireAdmin(w, user) {
		return
	}
	siteID := h.getSiteID(r)

	switch r.Method {
	case "GET":
		if idStr != "" {
			id, _ := strconv.ParseInt(idStr, 10, 64)
			med, err := h.db.GetMedia(id)
			if err != nil {
				notFound(w, "Media")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"media": med})
			return
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		var folderID *int64
		if fid := r.URL.Query().Get("folder_id"); fid != "" {
			if v, err := strconv.ParseInt(fid, 10, 64); err == nil && v > 0 {
				folderID = &v
			}
		}
		items, err := h.db.ListMedia(siteID, folderID, offset, limit)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"media": items})

	case "POST":
		if idStr == "regenerate" {
			h.regenerateThumbnails(w, r, siteID, user)
			return
		}
		var folderID *int64
		if fid := r.URL.Query().Get("folder_id"); fid != "" {
			if v, err := strconv.ParseInt(fid, 10, 64); err == nil && v > 0 {
				folderID = &v
			}
		}
		h.uploadMedia(w, r, siteID, user, 0, folderID)
		return

	case "PUT":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		h.uploadMedia(w, r, siteID, user, id, nil)
		return

	case "PATCH":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		med, err := h.db.GetMedia(id)
		if err != nil {
			notFound(w, "Media")
			return
		}
		var body struct {
			OriginalName string `json:"original_name"`
			AltText      string `json:"alt_text"`
			Description  string `json:"description"`
			FolderID     *int64 `json:"folder_id"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.OriginalName != "" {
			med.OriginalName = body.OriginalName
		}
		med.AltText = body.AltText
		med.Description = body.Description
		if body.FolderID != nil {
			med.FolderID = body.FolderID
		}
		if err := h.db.UpdateMedia(med); err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"media": med})

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		med, err := h.db.GetMedia(id)
		if err != nil {
			notFound(w, "Media")
			return
		}
		if err := h.db.DeleteMedia(id); err != nil {
			serverError(w, err)
			return
		}
		os.Remove(filepath.Join(h.cfg.DataDir, "sites", fmt.Sprint(siteID), med.Path))
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) handleMediaFolders(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if !requireAdmin(w, user) {
		return
	}
	siteID := h.getSiteID(r)

	switch r.Method {
	case "GET":
		folders, err := h.db.ListMediaFolders(siteID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"folders": folders})

	case "POST":
		var body struct {
			Name     string `json:"name"`
			ParentID *int64 `json:"parent_id"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.Name == "" {
			badRequest(w, "Name is required")
			return
		}
		folder, err := h.db.CreateMediaFolder(siteID, body.Name, body.ParentID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"folder": folder})

	case "PUT":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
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
		if err := h.db.UpdateMediaFolder(id, body.Name); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.DeleteMediaFolder(id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) uploadMedia(w http.ResponseWriter, r *http.Request, siteID int64, user *models.User, replaceID int64, folderID *int64) {
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		badRequest(w, "File too large")
		return
	}

	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		badRequest(w, "No file provided")
		return
	}

	mediaDir := filepath.Join(h.cfg.DataDir, "sites", fmt.Sprint(siteID), "media")
	if err := os.MkdirAll(mediaDir, 0755); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Cannot create media directory"})
		return
	}

	var created []*models.Media
	for _, header := range files {
		file, err := header.Open()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Cannot open uploaded file"})
			return
		}

		ext := filepath.Ext(header.Filename)
		filename := fmt.Sprintf("%d%s", models.TimestampNow().UnixMilli(), ext)
		dst := filepath.Join(mediaDir, filename)

		out, err := os.Create(dst)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Cannot save file"})
			return
		}

		written, err := io.Copy(out, file)
		out.Close()
		file.Close()
		if err != nil {
			os.Remove(dst)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Write error"})
			return
		}

		med := &models.Media{
			SiteID:       siteID,
			FolderID:     folderID,
			Filename:     filename,
			OriginalName: header.Filename,
			Path:         filepath.Join("media", filename),
			MimeType:     header.Header.Get("Content-Type"),
			SizeBytes:    written,
			UploadedBy:   user.ID,
		}

		if replaceID > 0 {
			existing, err := h.db.GetMedia(replaceID)
			if err != nil {
				os.Remove(dst)
				notFound(w, "Original media")
				return
			}

			srcPath := filepath.Join(h.cfg.DataDir, "sites", fmt.Sprint(siteID), existing.Path)
			mv := &models.MediaVersion{
				MediaID:    existing.ID,
				Version:    1,
				Filename:   existing.Filename,
				Path:       existing.Path,
				SizeBytes:  existing.SizeBytes,
				UploadedBy: existing.UploadedBy,
			}

			versions, verr := h.db.ListMediaVersions(existing.ID)
			if verr == nil {
				mv.Version = len(versions) + 1
			}

			h.db.CreateMediaVersion(mv)
			os.Remove(srcPath)
			med.ID = replaceID
		}

		if media.IsImage(med.MimeType) {
			info, thumbPath, err := media.ProcessImage(dst)
			if err != nil {
				log.Printf("Image processing: %s", err)
			} else {
				med.Width = info.Width
				med.Height = info.Height
				med.ThumbnailPath = filepath.Join("media", filepath.Base(thumbPath))
			}
		}

		if replaceID > 0 {
			if err := h.db.UpdateMedia(med); err != nil {
				os.Remove(dst)
				serverError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"media": med})
			return
		}

		c, err := h.db.CreateMedia(med)
		if err != nil {
			os.Remove(dst)
			serverError(w, err)
			return
		}
		created = append(created, c)
	}

	writeJSON(w, http.StatusCreated, map[string]any{"media": created, "count": len(created)})
}

func (h *Handler) regenerateThumbnails(w http.ResponseWriter, r *http.Request, siteID int64, user *models.User) {
	if !requireAdmin(w, user) {
		return
	}

	items, err := h.db.ListMediaMissingThumbnails(siteID)
	if err != nil {
		serverError(w, err)
		return
	}

	var results []map[string]any
	for _, m := range items {
		srcPath := filepath.Join(h.cfg.DataDir, "sites", fmt.Sprint(siteID), m.Path)
		info, thumbPath, err := media.ProcessImage(srcPath)
		if err != nil {
			results = append(results, map[string]any{
				"id":    m.ID,
				"name":  m.OriginalName,
				"error": err.Error(),
			})
			log.Printf("Thumbnail regeneration failed for %s: %s", m.OriginalName, err)
			continue
		}
		m.Width = info.Width
		m.Height = info.Height
		m.ThumbnailPath = filepath.Join("media", filepath.Base(thumbPath))
		if err := h.db.UpdateMedia(&m); err != nil {
			results = append(results, map[string]any{
				"id":    m.ID,
				"name":  m.OriginalName,
				"error": err.Error(),
			})
			log.Printf("Thumbnail update failed for %s: %s", m.OriginalName, err)
			continue
		}
		results = append(results, map[string]any{
			"id":     m.ID,
			"name":   m.OriginalName,
			"status": "ok",
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{"results": results, "total": len(items)})
}
