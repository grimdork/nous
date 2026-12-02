package handlers

import (
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/media"
	"github.com/grimdork/nous/internal/models"
)

var restrictedMimeTypes = map[string]bool{
	"image/jpeg":         true,
	"image/png":          true,
	"image/gif":          true,
	"image/webp":         true,
	"application/pdf":    true,
	"text/markdown":      true,
	"text/x-markdown":    true,
	"application/msword": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"application/vnd.ms-excel": true,
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         true,
	"application/vnd.ms-powerpoint":                                             true,
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": true,
	"application/vnd.oasis.opendocument.text":                                   true,
	"application/vnd.oasis.opendocument.spreadsheet":                            true,
	"application/vnd.oasis.opendocument.presentation":                           true,
	"text/csv":        true,
	"text/rtf":        true,
	"application/rtf": true,
	"application/zip": true,
}

func (h *Handler) handleMedia(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	siteID := h.getSiteID(r)

	switch r.Method {
	case "GET":
		if idStr != "" {
			id, ok := parseID(w, idStr)
			if !ok {
				return
			}
			med, err := h.db.GetMediaForSite(siteID, id)
			if err != nil {
				notFound(w, "Media")
				return
			}
			if !user.IsEditor() && user.IsContributor() && med.UploadedBy != user.ID {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "Access denied"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"media": med})
			return
		}
		offset, limit := parsePagination(r, 50, 200)
		var folderID *int64
		if fid := r.URL.Query().Get("folder_id"); fid != "" {
			if v, err := strconv.ParseInt(fid, 10, 64); err == nil && v > 0 {
				folderID = &v
			}
		}
		folders, ferr := h.db.ListMediaFolders(siteID)
		if ferr != nil {
			serverError(w, ferr)
			return
		}
		if user.IsContributor() {
			for _, f := range folders {
				if strings.Contains(f.Name, fmt.Sprintf("User %d", user.ID)) ||
					strings.Contains(f.Name, user.DisplayName) {
					folderID = &f.ID
					break
				}
			}
		}
		items, err := h.db.ListMedia(siteID, folderID, offset, limit)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"media": items, "folders": folders})

	case "POST":
		if idStr == "regenerate" {
			if !requireAdmin(w, user) {
				return
			}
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
		med, err := h.db.GetMediaForSite(siteID, id)
		if err != nil {
			notFound(w, "Media")
			return
		}
		if !user.IsEditor() && med.UploadedBy != user.ID {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "You can only replace your own files"})
			return
		}
		if user.IsContributor() {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Contributors cannot replace files"})
			return
		}
		h.uploadMedia(w, r, siteID, user, id, nil)
		return

	case "PATCH":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		med, err := h.db.GetMediaForSite(siteID, id)
		if err != nil {
			notFound(w, "Media")
			return
		}
		if !user.IsEditor() && med.UploadedBy != user.ID {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "You can only edit your own files"})
			return
		}
		if user.IsContributor() {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Contributors cannot edit files"})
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
		if err := h.db.UpdateMediaForSite(siteID, med); err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"media": med})

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		med, err := h.db.GetMediaForSite(siteID, id)
		if err != nil {
			notFound(w, "Media")
			return
		}
		if !user.IsEditor() && med.UploadedBy != user.ID {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "You can only delete your own files"})
			return
		}
		if user.IsContributor() {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Contributors cannot delete files"})
			return
		}
		if err := h.db.DeleteMediaForSite(siteID, id); err != nil {
			serverError(w, err)
			return
		}
		if err := os.Remove(filepath.Join(h.cfg.DataDir, "sites", fmt.Sprint(siteID), med.Path)); err != nil && !os.IsNotExist(err) {
			fx.Flogln(os.Stderr, "Removing media file {}: {}", med.Path, err)
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) handleMediaFolders(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if !requireEditor(w, user) {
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
		if err := h.db.UpdateMediaFolderForSite(siteID, id, body.Name); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.DeleteMediaFolderForSite(siteID, id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}

var uploadSeq atomic.Uint64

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

	if !user.IsEditor() {
		settings, err := h.db.GetAllSettings(siteID)
		if err == nil {
			restrictedMax := int64(10 * 1024 * 1024)
			if v := settings["restricted_max_upload_size"]; v != "" {
				if parsed, err := strconv.ParseInt(v, 10, 64); err == nil && parsed > 0 {
					restrictedMax = parsed
				}
			}
			allowedTypes := restrictedMimeTypes
			if v := settings["restricted_allowed_types"]; v != "" {
				allowedTypes = make(map[string]bool)
				for _, t := range strings.Split(v, ",") {
					allowedTypes[strings.TrimSpace(t)] = true
				}
			}

			for _, header := range files {
				if header.Size > restrictedMax {
					badRequest(w, fmt.Sprintf("File too large (max %d bytes)", restrictedMax))
					return
				}
				mimeType, err := sniffHeaderMime(header)
				if err != nil {
					serverError(w, err)
					return
				}
				if !allowedTypes[mimeType] {
					badRequest(w, fmt.Sprintf("File type %s is not allowed", mimeType))
					return
				}
			}
		}

		if !user.IsAdministrator() {
			quota := int64(500 * 1024 * 1024)
			if err == nil {
				if v := settings["media_quota"]; v != "" {
					if parsed, err := strconv.ParseInt(v, 10, 64); err == nil && parsed > 0 {
						quota = parsed
					}
				}
			}
			usage, uerr := h.db.GetUserMediaUsage(siteID, user.ID)
			if uerr == nil {
				var totalSize int64
				for _, header := range files {
					totalSize += header.Size
				}
				if usage+totalSize > quota {
					badRequest(w, fmt.Sprintf("Upload quota exceeded (%d/%d bytes)", usage+totalSize, quota))
					return
				}
			}
		}

		if user.IsContributor() {
			if folderID == nil {
				folders, ferr := h.db.ListMediaFolders(siteID)
				if ferr == nil {
					for _, f := range folders {
						if strings.Contains(f.Name, fmt.Sprintf("User %d", user.ID)) ||
							strings.Contains(f.Name, user.DisplayName) {
							folderID = &f.ID
							break
						}
					}
				}
			}
		}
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
		filename := fmt.Sprintf("%d-%d%s", models.TimestampNow().UnixMilli(), uploadSeq.Add(1), ext)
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
			res, err := h.db.ReplaceMedia(r.Context(), replaceID, med)
			if err != nil {
				os.Remove(dst)
				notFound(w, "Original media")
				return
			}
			srcPath := filepath.Join(h.cfg.DataDir, "sites", fmt.Sprint(siteID), res.OldPath)
			if err := os.Remove(srcPath); err != nil && !os.IsNotExist(err) {
				fx.Flogln(os.Stderr, "Removing replaced media file {}: {}", srcPath, err)
			}
		}

		if media.IsImage(med.MimeType) {
			info, thumbPath, err := media.ProcessImage(dst)
			if err != nil {
				fx.Flogln(os.Stderr, "Image processing: {}", err)
			} else {
				med.Width = info.Width
				med.Height = info.Height
				med.ThumbnailPath = filepath.Join("media", filepath.Base(thumbPath))
			}
		}

		if replaceID > 0 {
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

func sniffHeaderMime(header *multipart.FileHeader) (string, error) {
	f, err := header.Open()
	if err != nil {
		return "", fmt.Errorf("opening uploaded file: %w", err)
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := io.ReadFull(f, buf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", fmt.Errorf("reading uploaded file header: %w", err)
	}
	detected := http.DetectContentType(buf[:n])
	if mediaType, _, err := mime.ParseMediaType(detected); err == nil {
		return mediaType, nil
	}
	return detected, nil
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
			fx.Flogln(os.Stderr, "Thumbnail regeneration failed for {}: {}", m.OriginalName, err)
			continue
		}
		m.Width = info.Width
		m.Height = info.Height
		m.ThumbnailPath = filepath.Join("media", filepath.Base(thumbPath))
		if err := h.db.UpdateMediaForSite(m.SiteID, &m); err != nil {
			results = append(results, map[string]any{
				"id":    m.ID,
				"name":  m.OriginalName,
				"error": "thumbnail update failed",
			})
			fx.Flogln(os.Stderr, "Thumbnail update failed for {}: {}", m.OriginalName, err)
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
