package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/grimdork/nous/internal/models"
	"github.com/grimdork/nous/internal/plugin"
)

// POST /api/plugins/install — install from remote manifest URL
func (h *Handler) handlePluginInstall(w http.ResponseWriter, r *http.Request, user *models.User) {
	if r.Method != "POST" {
		methodNotAllowed(w)
		return
	}
	if !requireEditor(w, user) {
		return
	}
	if h.plugins == nil {
		serverError(w, errNoPlugins())
		return
	}

	var body struct {
		ManifestURL string `json:"manifest_url"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.ManifestURL == "" {
		badRequest(w, "manifest_url required")
		return
	}

	result, err := h.plugins.Install(body.ManifestURL)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"plugin": result})
}

// DELETE /api/plugins/{id} — uninstall
func (h *Handler) handlePluginUninstall(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if r.Method != "DELETE" {
		methodNotAllowed(w)
		return
	}
	if !requireEditor(w, user) {
		return
	}
	if h.plugins == nil {
		serverError(w, errNoPlugins())
		return
	}

	if err := h.plugins.Uninstall(idStr); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

// POST /api/plugins/{id}/update — check and apply update
func (h *Handler) handlePluginUpdate(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if r.Method != "POST" {
		methodNotAllowed(w)
		return
	}
	if !requireEditor(w, user) {
		return
	}
	if h.plugins == nil {
		serverError(w, errNoPlugins())
		return
	}

	result, err := h.plugins.Update(idStr)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"plugin": result})
}

// GET /api/plugins/updates — check all plugins for available updates
func (h *Handler) handlePluginUpdates(w http.ResponseWriter, r *http.Request, user *models.User) {
	if r.Method != "GET" {
		methodNotAllowed(w)
		return
	}
	if !requireEditor(w, user) {
		return
	}
	if h.plugins == nil {
		writeJSON(w, http.StatusOK, map[string]any{"updates": []any{}})
		return
	}

	updates := h.plugins.CheckUpdates()
	if updates == nil {
		updates = []plugin.UpdateAvailable{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"updates": updates})
}

// POST /api/plugins/package — package a plugin into ZIP + remote manifest
func (h *Handler) handlePluginPackage(w http.ResponseWriter, r *http.Request, user *models.User) {
	if r.Method != "POST" {
		methodNotAllowed(w)
		return
	}
	if !requireEditor(w, user) {
		return
	}
	if h.plugins == nil {
		serverError(w, errNoPlugins())
		return
	}

	var body struct {
		ID          string `json:"id"`
		SrcDir      string `json:"src_dir"`
		OutputDir   string `json:"output_dir"`
		Name        string `json:"name,omitempty"`
		Author      string `json:"author,omitempty"`
		Version     string `json:"version,omitempty"`
		APIVersion  string `json:"api_version,omitempty"`
		Description string `json:"description,omitempty"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.ID == "" {
		badRequest(w, "id required")
		return
	}
	if strings.ContainsAny(body.ID, `/\\`) || body.ID == "." || body.ID == ".." {
		badRequest(w, "invalid plugin id")
		return
	}
	if body.SrcDir == "" {
		body.SrcDir = filepath.Join(h.cfg.DataDir, "plugins", body.ID)
	}
	body.OutputDir = filepath.Join(h.cfg.DataDir, "plugins", "packages")

	opts := &plugin.PackageOpts{
		ID:          body.ID,
		Name:        body.Name,
		Author:      body.Author,
		Version:     body.Version,
		APIVersion:  body.APIVersion,
		Description: body.Description,
	}

	result, err := h.plugins.PackagePlugin(body.SrcDir, body.OutputDir, opts)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"zip_name": body.ID + "-" + result.Manifest.Version + ".zip",
		"sha512":   result.SHA512,
		"manifest": result.Manifest,
	})
}

// GET /api/plugins/{id}/package/{file} — download a packaged file
func (h *Handler) handlePluginPackageDownload(w http.ResponseWriter, r *http.Request, idStr, fileName string, user *models.User) {
	if r.Method != "GET" {
		methodNotAllowed(w)
		return
	}
	if !requireEditor(w, user) {
		return
	}
	pkgDir := filepath.Join(h.cfg.DataDir, "plugins", "packages")
	filePath := filepath.Join(pkgDir, fileName)

	// Prevent path traversal
	if filepath.Clean(filePath) != filePath || filepath.Base(fileName) != fileName || !strings.HasPrefix(filePath, pkgDir+string(filepath.Separator)) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	info, err := os.Lstat(filePath)
	if os.IsNotExist(err) {
		notFound(w, "File")
		return
	}
	if err != nil || !info.Mode().IsRegular() {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename=\""+fileName+"\"")
	http.ServeFile(w, r, filePath)
}

func errNoPlugins() error {
	return &plugin.ErrEngineDisabled{}
}

// POST /api/plugins/{id}/disable — disable a plugin
func (h *Handler) handlePluginDisable(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if r.Method != "POST" {
		methodNotAllowed(w)
		return
	}
	if !requireEditor(w, user) {
		return
	}
	if h.plugins == nil {
		serverError(w, errNoPlugins())
		return
	}
	if err := h.plugins.Disable(idStr); err != nil {
		if strings.Contains(err.Error(), "not found") {
			notFound(w, "Plugin")
		} else {
			serverError(w, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

// POST /api/plugins/{id}/enable — enable a plugin
func (h *Handler) handlePluginEnable(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if r.Method != "POST" {
		methodNotAllowed(w)
		return
	}
	if !requireEditor(w, user) {
		return
	}
	if h.plugins == nil {
		serverError(w, errNoPlugins())
		return
	}
	h.plugins.Enable(idStr)
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}
