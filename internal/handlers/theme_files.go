package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (h *Handler) handleThemeFiles(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		badRequest(w, "Theme name required")
		return
	}
	safeName, err := safeThemeName(name)
	if err != nil {
		badRequest(w, "Invalid theme name")
		return
	}

	themeDir := filepath.Join(h.cfg.DataDir, "themes", safeName)
	if _, err := os.Stat(themeDir); os.IsNotExist(err) {
		notFound(w, "Theme")
		return
	}

	switch r.Method {
	case "GET":
		filePath := r.URL.Query().Get("path")
		if filePath != "" {
			h.getThemeFile(w, r, themeDir, filePath)
			return
		}
		h.listThemeFiles(w, r, themeDir)
	case "PUT":
		filePath := r.URL.Query().Get("path")
		if filePath == "" {
			badRequest(w, "Path required")
			return
		}
		h.saveThemeFile(w, r, themeDir, filePath)
	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) listThemeFiles(w http.ResponseWriter, r *http.Request, themeDir string) {
	var files []string
	adminDir := filepath.Join(themeDir, "admin")

	err := filepath.Walk(themeDir, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if fi.IsDir() {
			return nil
		}
		if strings.HasPrefix(path, adminDir+string(filepath.Separator)) {
			return nil
		}
		rel, err := filepath.Rel(themeDir, path)
		if err != nil {
			return err
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		serverError(w, fmt.Errorf("failed to list files: %w", err))
		return
	}
	if files == nil {
		files = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": files})
}

func resolveThemePath(themeDir, filePath string) (string, error) {
	cleanPath := filepath.Clean(filePath)
	if strings.HasPrefix(cleanPath, "..") || strings.HasPrefix(cleanPath, string(filepath.Separator)) {
		return "", fmt.Errorf("Invalid path")
	}
	fullPath := filepath.Join(themeDir, cleanPath)
	if !strings.HasPrefix(fullPath, filepath.Clean(themeDir)+string(filepath.Separator)) && fullPath != filepath.Clean(themeDir) {
		return "", fmt.Errorf("Path traversal denied")
	}
	return fullPath, nil
}

func (h *Handler) getThemeFile(w http.ResponseWriter, r *http.Request, themeDir, filePath string) {
	fullPath, err := resolveThemePath(themeDir, filePath)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		notFound(w, "File")
		return
	}
	content, err := os.ReadFile(fullPath)
	if err != nil {
		serverError(w, fmt.Errorf("failed to read file: %w", err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"content": string(content), "path": filepath.Clean(filePath)})
}

func (h *Handler) saveThemeFile(w http.ResponseWriter, r *http.Request, themeDir, filePath string) {
	fullPath, err := resolveThemePath(themeDir, filePath)
	if err != nil {
		badRequest(w, err.Error())
		return
	}

	var body struct {
		Content string `json:"content"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	if err := os.WriteFile(fullPath, []byte(body.Content), 0644); err != nil {
		serverError(w, fmt.Errorf("failed to write file: %w", err))
		return
	}
	writeOK(w)
}
