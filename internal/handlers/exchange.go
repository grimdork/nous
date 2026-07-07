package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/exchange"
	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handleExport(w http.ResponseWriter, r *http.Request, user *models.User) {
	if !requireEditor(w, user) {
		return
	}
	if r.Method != "POST" {
		methodNotAllowed(w)
		return
	}

	siteID := h.getSiteID(r)
	exp, err := exchange.ExportSite(h.db, siteID)
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, exp)
}

func (h *Handler) handleImport(w http.ResponseWriter, r *http.Request, user *models.User) {
	if !requireEditor(w, user) {
		return
	}
	if r.Method != "POST" {
		methodNotAllowed(w)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 50<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		badRequest(w, "File too large")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		badRequest(w, "No file provided")
		return
	}
	defer file.Close()

	tmpPath := filepath.Join(os.TempDir(), "nous_import_"+header.Filename)
	out, err := os.Create(tmpPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Cannot save upload"})
		return
	}

	if _, err := io.Copy(out, file); err != nil {
		out.Close()
		os.Remove(tmpPath)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Write error"})
		return
	}
	out.Close()

	format := r.FormValue("format")
	if format == "" {
		ext := strings.ToLower(filepath.Ext(header.Filename))
		switch ext {
		case ".xml", ".wxr":
			format = "wordpress"
		case ".json":
			format = "nous-json"
		default:
			format = "wordpress"
		}
	}

	go func() {
		defer os.Remove(tmpPath)
		var err error
		switch format {
		case "nous-json":
			err = exchange.ImportJSON(h.db, tmpPath, user.ID)
		case "wordpress":
			err = exchange.ImportWXR(h.db, tmpPath, user.ID)
		default:
			err = fmt.Errorf("unsupported format: %s", format)
		}
		if err != nil {
			fx.Flogln(os.Stderr, "Import error: {}", err)
		} else {
			fx.Flogln(os.Stderr, "Import complete: {}", header.Filename)
		}
	}()

	writeJSON(w, http.StatusAccepted, map[string]string{"status": "importing"})
}
