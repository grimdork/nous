package handlers

import (
	"net/http"

	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handlePlugins(w http.ResponseWriter, r *http.Request, idStr string, parts []string, user *models.User) {
	// Sub-routes without a plugin ID
	if idStr == "install" && len(parts) == 2 {
		h.handlePluginInstall(w, r, user)
		return
	}
	if idStr == "updates" && len(parts) == 2 {
		h.handlePluginUpdates(w, r, user)
		return
	}
	if idStr == "package" && len(parts) == 2 {
		h.handlePluginPackage(w, r, user)
		return
	}

	// Sub-routes with a plugin ID
	if idStr != "" {
		if len(parts) >= 4 && parts[2] == "admin" && parts[3] == "rpc" {
			h.handlePluginAdminRPC(w, r, idStr, user)
			return
		}
		if len(parts) >= 3 && parts[2] == "update" {
			h.handlePluginUpdate(w, r, idStr, user)
			return
		}
		if len(parts) >= 3 && parts[2] == "uninstall" {
			h.handlePluginUninstall(w, r, idStr, user)
			return
		}
		if len(parts) >= 3 && parts[2] == "disable" {
			h.handlePluginDisable(w, r, idStr, user)
			return
		}
		if len(parts) >= 3 && parts[2] == "enable" {
			h.handlePluginEnable(w, r, idStr, user)
			return
		}
		if len(parts) >= 4 && parts[2] == "package" {
			h.handlePluginPackageDownload(w, r, idStr, parts[3], user)
			return
		}
	}

	if h.plugins == nil {
		if idStr != "" {
			notFound(w, "Plugin")
		} else {
			writeJSON(w, http.StatusOK, map[string]any{"plugins": []any{}})
		}
		return
	}

	if !requireEditor(w, user) {
		return
	}

	switch r.Method {
	case "GET":
		if idStr != "" {
			pi := h.plugins.Get(idStr)
			if pi == nil {
				notFound(w, "Plugin")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"plugin": pi.Meta})
			return
		}
		plugins := h.plugins.List()
		list := make([]any, len(plugins))
		for i, p := range plugins {
			list[i] = p.Meta
		}
		writeJSON(w, http.StatusOK, map[string]any{"plugins": list})

	case "POST":
		if idStr == "" {
			badRequest(w, "Plugin ID required")
			return
		}
		pi := h.plugins.Get(idStr)
		if pi == nil {
			notFound(w, "Plugin")
			return
		}

		var body struct {
			Action string                 `json:"action"`
			Args   map[string]interface{} `json:"args"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}

		// Permission check for admin_tools
		if body.Args != nil {
			if cap, ok := body.Args["capability"].(string); ok && cap == "admin_tools" {
				toolID, _ := body.Args["tool_id"].(string)
				if !h.plugins.CheckRole(idStr, toolID, user) {
					writeJSON(w, http.StatusForbidden, map[string]string{"error": "Insufficient permissions"})
					return
				}
			}
		}

		result, err := h.plugins.Invoke(idStr, body.Args)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"result": result})

	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) handlePluginAdminRPC(w http.ResponseWriter, r *http.Request, pluginID string, user *models.User) {
	if h.plugins == nil {
		notFound(w, "Plugin")
		return
	}
	if !requireEditor(w, user) {
		return
	}

	pi := h.plugins.Get(pluginID)
	if pi == nil {
		notFound(w, "Plugin")
		return
	}

	var body struct {
		Method string                 `json:"method"`
		Params map[string]interface{} `json:"params"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	// The method name IS the tool_id for permission checking
	if !h.plugins.CheckRole(pluginID, body.Method, user) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Insufficient permissions"})
		return
	}

	args := map[string]interface{}{
		"capability": "admin_tools",
		"method":     "rpc",
		"tool_id":    body.Method,
		"params":     body.Params,
	}

	result, err := h.plugins.Invoke(pluginID, args)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": result})
}
