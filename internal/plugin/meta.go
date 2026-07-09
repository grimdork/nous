package plugin

import (
	"fmt"
	"sort"

	"github.com/d5/tengo/v2"
)

func (e *Engine) readMeta(id string, compiled *tengo.Compiled) *PluginMeta {
	m := &PluginMeta{ID: id}

	if v := compiled.Get("plugin_name"); v != nil {
		m.Name = toString(v.Value())
	}
	if v := compiled.Get("plugin_author"); v != nil {
		m.Author = toString(v.Value())
	}
	if v := compiled.Get("plugin_version"); v != nil {
		m.Version = toString(v.Value())
	}
	if v := compiled.Get("plugin_api_version"); v != nil {
		m.APIVersion = toString(v.Value())
	}
	if v := compiled.Get("plugin_description"); v != nil {
		m.Description = toString(v.Value())
	}

	// Editor buttons
	if v := compiled.Get("editor_buttons"); v != nil {
		if arr, ok := v.Value().([]interface{}); ok {
			for _, item := range arr {
				if m2, ok := item.(map[string]interface{}); ok {
					btn := EditorButton{
						ID:    toString(m2["id"]),
						Label: toString(m2["label"]),
					}
					if btn.ID != "" {
						m.Capabilities.EditorButtons = append(m.Capabilities.EditorButtons, btn)
					}
				}
			}
		}
	}

	// Filters — sorted by Order
	if v := compiled.Get("filters"); v != nil {
		if arr, ok := v.Value().([]interface{}); ok {
			for _, item := range arr {
				if m2, ok := item.(map[string]interface{}); ok {
					f := FilterDef{
						Name:  toString(m2["name"]),
						Stage: toString(m2["stage"]),
						Order: toInt(m2["order"]),
					}
					if f.Name != "" {
						m.Capabilities.Filters = append(m.Capabilities.Filters, f)
					}
				}
			}
			sort.Slice(m.Capabilities.Filters, func(i, j int) bool {
				return m.Capabilities.Filters[i].Order < m.Capabilities.Filters[j].Order
			})
		}
	}

	// Triggers
	if v := compiled.Get("triggers"); v != nil {
		if arr, ok := v.Value().([]interface{}); ok {
			for _, item := range arr {
				if m2, ok := item.(map[string]interface{}); ok {
					t := TriggerDef{
						Name:        toString(m2["name"]),
						Event:       toString(m2["event"]),
						TriggerRole: toString(m2["trigger_role"]),
					}
					if t.Name != "" {
						m.Capabilities.Triggers = append(m.Capabilities.Triggers, t)
					}
				}
			}
		}
	}

	// Admin tools
	if v := compiled.Get("admin_tools"); v != nil {
		if arr, ok := v.Value().([]interface{}); ok {
			for _, item := range arr {
				if m2, ok := item.(map[string]interface{}); ok {
					t := AdminTool{
						ID:    toString(m2["id"]),
						Label: toString(m2["label"]),
					}
					t.MinRole = toString(m2["min_role"])
					if t.MinRole == "" {
						t.MinRole = "administrator"
					}
					if t.ID != "" {
						m.Capabilities.AdminTools = append(m.Capabilities.AdminTools, t)
					}
				}
			}
		}
	}

	// Page types
	if v := compiled.Get("page_types"); v != nil {
		if arr, ok := v.Value().([]interface{}); ok {
			for _, item := range arr {
				if m2, ok := item.(map[string]interface{}); ok {
					pt := PageType{
						ID:    toString(m2["id"]),
						Label: toString(m2["label"]),
					}
					if pt.ID != "" {
						m.Capabilities.PageTypes = append(m.Capabilities.PageTypes, pt)
					}
				}
			}
		}
	}

	// Sidebar widgets
	if v := compiled.Get("sidebar_widgets"); v != nil {
		if arr, ok := v.Value().([]interface{}); ok {
			for _, item := range arr {
				if m2, ok := item.(map[string]interface{}); ok {
					sw := SidebarWidget{
						ID:    toString(m2["id"]),
						Label: toString(m2["label"]),
					}
					if pts, ok := m2["page_types"].([]interface{}); ok {
						for _, pt := range pts {
							sw.PageTypes = append(sw.PageTypes, toString(pt))
						}
					}
					if sw.ID != "" {
						m.Capabilities.SidebarWidgets = append(m.Capabilities.SidebarWidgets, sw)
					}
				}
			}
		}
	}

	// Plugin handlers
	if v := compiled.Get("plugin_handlers"); v != nil {
		if arr, ok := v.Value().([]interface{}); ok {
			for _, item := range arr {
				if m2, ok := item.(map[string]interface{}); ok {
					h := PluginHandlerDef{
						Method:  toString(m2["method"]),
						Path:    toString(m2["path"]),
						Summary: toString(m2["summary"]),
					}
					if h.Method != "" && h.Path != "" {
						m.Capabilities.PluginHandlers = append(m.Capabilities.PluginHandlers, h)
					}
				}
			}
		}
	}

	return m
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	case []byte:
		return string(s)
	default:
		return fmt.Sprint(v)
	}
}

func toInt(v interface{}) int {
	if v == nil {
		return 0
	}
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}
