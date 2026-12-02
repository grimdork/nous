package handlers

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/grimdork/climate/fx"
)

func safeThemeName(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("empty theme name")
	}
	if strings.Contains(name, "..") {
		return "", fmt.Errorf("invalid theme name: %s", name)
	}
	if strings.ContainsAny(name, "/\\") {
		return "", fmt.Errorf("invalid theme name: %s", name)
	}
	if strings.Contains(name, "\x00") {
		return "", fmt.Errorf("invalid theme name")
	}
	return name, nil
}

func (h *Handler) exportTheme(w http.ResponseWriter, r *http.Request) {
	name, err := safeThemeName(r.URL.Query().Get("name"))
	if err != nil {
		badRequest(w, "Invalid theme name")
		return
	}

	themeDir := filepath.Join(h.cfg.DataDir, "themes", name)
	if _, err := os.Stat(themeDir); os.IsNotExist(err) {
		notFound(w, "Theme")
		return
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	err = filepath.Walk(themeDir, func(path string, fi os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if fi.IsDir() {
			return nil
		}
		relPath, err := filepath.Rel(themeDir, path)
		if err != nil {
			return err
		}
		w, err := zw.Create(relPath)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	})
	if err != nil {
		fx.Flogln(os.Stderr, "Error creating theme archive: {}", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to create archive"})
		return
	}
	zw.Close()

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.zip"`, name))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", buf.Len()))
	w.Write(buf.Bytes())
}

func (h *Handler) importTheme(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 50<<20)
	if err := r.ParseMultipartForm(50 << 20); err != nil {
		badRequest(w, "File too large")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		badRequest(w, "No file provided")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to read file"})
		return
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		badRequest(w, "Invalid zip file")
		return
	}

	var themeName string
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "theme.json") && !f.FileInfo().IsDir() {
			rc, err := f.Open()
			if err != nil {
				serverError(w, err)
				return
			}
			tjData, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				serverError(w, err)
				return
			}

			var tj struct {
				Name string `json:"name"`
			}
			if err := json.Unmarshal(tjData, &tj); err == nil && tj.Name != "" {
				themeName = tj.Name
			}
			break
		}
	}

	if themeName == "" {
		badRequest(w, "No valid theme.json found in archive")
		return
	}

	safeName, err := safeThemeName(themeName)
	if err != nil {
		badRequest(w, "Invalid theme name in theme.json")
		return
	}

	themeDir := filepath.Join(h.cfg.DataDir, "themes", safeName)
	if _, err := os.Stat(themeDir); err == nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Theme directory already exists"})
		return
	}

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		fpath := filepath.Clean(f.Name)
		dstPath := filepath.Join(themeDir, fpath)
		if !strings.HasPrefix(dstPath, filepath.Clean(themeDir)+string(filepath.Separator)) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			serverError(w, err)
			return
		}
		rc, err := f.Open()
		if err != nil {
			serverError(w, err)
			return
		}
		content, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			serverError(w, err)
			return
		}
		if err := os.WriteFile(dstPath, content, 0644); err != nil {
			serverError(w, err)
			return
		}
	}

	info := themeInfo{Name: themeName}
	tjPath := filepath.Join(themeDir, "theme.json")
	tj, _ := readThemeJSON(tjPath)
	if tj != nil {
		info.Title = strVal(tj["title"], themeName)
		info.Version = strVal(tj["version"], "1.0.0")
		info.Author = strVal(tj["author"], "")
		info.Description = strVal(tj["description"], "")
	}

	writeJSON(w, http.StatusCreated, map[string]any{"theme": info})
}
