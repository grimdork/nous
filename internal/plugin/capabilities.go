package plugin

import (
	"github.com/grimdork/nous/internal/models"
)

func (e *Engine) HasCapabilityByFilter(stage string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, p := range e.plugins {
		if p.Meta.Error != "" || !p.Meta.Enabled {
			continue
		}
		for _, f := range p.Meta.Capabilities.Filters {
			if f.Stage == stage {
				return true
			}
		}
	}
	return false
}

func (e *Engine) HasTriggerByEvent(event string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, p := range e.plugins {
		if p.Meta.Error != "" || !p.Meta.Enabled {
			continue
		}
		for _, t := range p.Meta.Capabilities.Triggers {
			if t.Event == event {
				return true
			}
		}
	}
	return false
}

func (e *Engine) LookupHandler(pluginID, method, path string) *PluginHandlerDef {
	p := e.Get(pluginID)
	if p == nil || p.Meta.Error != "" || !p.Meta.Enabled {
		return nil
	}
	for _, h := range p.Meta.Capabilities.PluginHandlers {
		if h.Method == method && h.Path == path {
			return &h
		}
	}
	return nil
}

func (e *Engine) HasCapability(pluginID string, capName string) bool {
	p := e.Get(pluginID)
	if p == nil {
		return false
	}
	switch capName {
	case "editor_buttons":
		return len(p.Meta.Capabilities.EditorButtons) > 0
	case "filters":
		return len(p.Meta.Capabilities.Filters) > 0
	case "triggers":
		return len(p.Meta.Capabilities.Triggers) > 0
	case "admin_tools":
		return len(p.Meta.Capabilities.AdminTools) > 0
	case "page_types":
		return len(p.Meta.Capabilities.PageTypes) > 0
	case "sidebar_widgets":
		return len(p.Meta.Capabilities.SidebarWidgets) > 0
	}
	return false
}

func minRoleLevel(role string) int {
	switch role {
	case "contributor":
		return 0
	case "author":
		return 1
	case "editor":
		return 2
	case "administrator":
		return 3
	}
	return -1
}

func (e *Engine) CheckRole(pluginID, toolID string, user *models.User) bool {
	p := e.Get(pluginID)
	if p == nil {
		return false
	}
	for _, t := range p.Meta.Capabilities.AdminTools {
		if t.ID == toolID {
			return minRoleLevel(user.Role) >= minRoleLevel(t.MinRole)
		}
	}
	return false
}

func (e *Engine) RunFilter(pluginID, filterName string, content string, userRole string, extra ...map[string]interface{}) (string, error) {
	p := e.Get(pluginID)
	if p == nil || !p.Meta.Enabled {
		return content, nil
	}
	args := map[string]interface{}{
		"capability": "filters",
		"name":       filterName,
		"content":    content,
		"user_role":  userRole,
	}
	for _, m := range extra {
		for k, v := range m {
			args[k] = v
		}
	}
	result, err := e.Invoke(pluginID, args)
	if err != nil {
		return content, err
	}
	if m, ok := result.(map[string]interface{}); ok {
		if c, ok := m["content"].(string); ok {
			return c, nil
		}
	}
	return content, nil
}

func (e *Engine) RunTrigger(pluginID, triggerName, event string, pageData map[string]interface{}, user *models.User) (bool, string, error) {
	p := e.Get(pluginID)
	if p == nil || !p.Meta.Enabled {
		return true, "", nil
	}
	result, err := e.Invoke(pluginID, map[string]interface{}{
		"capability": "triggers",
		"name":       triggerName,
		"event":      event,
		"page":       pageData,
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"role":  user.Role,
			"name":  user.DisplayName,
		},
	})
	if err != nil {
		return true, "", err
	}
	if m, ok := result.(map[string]interface{}); ok {
		if allow, ok := m["allow"].(bool); ok && !allow {
			errMsg, _ := m["error"].(string)
			return false, errMsg, nil
		}
	}
	return true, "", nil
}
