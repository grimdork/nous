package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/d5/tengo/v2"
	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

type EditorButton struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type FilterDef struct {
	Name  string `json:"name"`
	Stage string `json:"stage"`
	Order int    `json:"order"`
}

type TriggerDef struct {
	Name        string `json:"name"`
	Event       string `json:"event"`
	TriggerRole string `json:"trigger_role,omitempty"`
}

type AdminTool struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	MinRole string `json:"min_role"`
}

type PluginHandlerDef struct {
	Method  string `json:"method"`
	Path    string `json:"path"`
	Summary string `json:"summary"`
}

type PageType struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type SidebarWidget struct {
	ID        string   `json:"id"`
	Label     string   `json:"label"`
	PageTypes []string `json:"page_types"`
}

type Capabilities struct {
	EditorButtons  []EditorButton      `json:"editor_buttons,omitempty"`
	Filters        []FilterDef         `json:"filters,omitempty"`
	Triggers       []TriggerDef        `json:"triggers,omitempty"`
	AdminTools     []AdminTool         `json:"admin_tools,omitempty"`
	PageTypes      []PageType          `json:"page_types,omitempty"`
	SidebarWidgets []SidebarWidget     `json:"sidebar_widgets,omitempty"`
	PluginHandlers []PluginHandlerDef  `json:"plugin_handlers,omitempty"`
}

type PluginMeta struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Author       string       `json:"author,omitempty"`
	Version      string       `json:"version"`
	APIVersion   string       `json:"api_version,omitempty"`
	Description  string       `json:"description"`
	Capabilities Capabilities `json:"capabilities"`
	Error        string       `json:"error,omitempty"`
	Enabled      bool         `json:"enabled"`
}

type PluginInstance struct {
	Meta     PluginMeta
	Compiled *tengo.Compiled
}

type Engine struct {
	mu            sync.RWMutex
	plugins       map[string]*PluginInstance
	dir           string
	cfg           *config.Config
	db            *database.DB
	mods          *tengo.ModuleMap
	version       string   // Nous version for API compatibility checks
	disabled      map[string]bool
	stateFilePath string
}

func NewEngine(cfg *config.Config, db *database.DB) (*Engine, error) {
	dir := filepath.Join(cfg.DataDir, "plugins")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("creating plugin dir: %w", err)
	}

	e := &Engine{
		plugins:       make(map[string]*PluginInstance),
		dir:           dir,
		cfg:           cfg,
		db:            db,
		version:       "dev",
		disabled:      make(map[string]bool),
		stateFilePath: filepath.Join(dir, ".state.json"),
	}

	e.buildModules()
	e.loadState()
	return e, nil
}

func (e *Engine) SetVersion(v string) {
	e.version = v
}

func (e *Engine) loadState() {
	data, err := os.ReadFile(e.stateFilePath)
	if err != nil {
		return
	}
	var st struct {
		Disabled []string `json:"disabled"`
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return
	}
	for _, id := range st.Disabled {
		e.disabled[id] = true
	}
}

func (e *Engine) saveState() {
	disabled := make([]string, 0, len(e.disabled))
	for id := range e.disabled {
		disabled = append(disabled, id)
	}
	data, err := json.Marshal(map[string]any{"disabled": disabled})
	if err != nil {
		return
	}
	os.WriteFile(e.stateFilePath, data, 0644)
}

func (e *Engine) Disable(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	p, ok := e.plugins[id]
	if !ok {
		return fmt.Errorf("plugin not found: %s", id)
	}
	e.disabled[id] = true
	p.Meta.Enabled = false
	e.saveState()
	return nil
}

func (e *Engine) Enable(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	p, ok := e.plugins[id]
	if !ok {
		return fmt.Errorf("plugin not found: %s", id)
	}
	delete(e.disabled, id)
	p.Meta.Enabled = true
	e.saveState()
	return nil
}

func (e *Engine) buildModules() {
	e.mods = tengo.NewModuleMap()
	e.mods.AddBuiltinModule("db", dbModule(e.db, e.cfg))
	e.mods.AddBuiltinModule("log", logModule())
	e.mods.AddBuiltinModule("util", utilModule())
	e.mods.AddBuiltinModule("schema", schemaModule(e.db))
	e.mods.AddBuiltinModule("text", textModule())
}

func (e *Engine) LoadAll() error {
	entries, err := os.ReadDir(e.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("reading plugin dir: %w", err)
	}

	var errs []string
	for _, entry := range entries {
		if entry.IsDir() {
			id := entry.Name()
			if _, err := os.Stat(filepath.Join(e.dir, id, "plugin.json")); os.IsNotExist(err) {
				continue
			}
			if err := e.LoadDir(id); err != nil {
				e.registerFailed(id, err.Error())
				errs = append(errs, fmt.Sprintf("%s: %s", id, err))
			}
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".tengo") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".tengo")
		if err := e.Load(id); err != nil {
			e.registerFailed(id, err.Error())
			errs = append(errs, fmt.Sprintf("%s: %s", id, err))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("plugin load errors: %s", strings.Join(errs, "; "))
	}
	return nil
}

func (e *Engine) LoadDir(id string) error {
	dir := filepath.Join(e.dir, id)
	mf, err := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if err != nil {
		return fmt.Errorf("reading plugin.json: %w", err)
	}

	var manifest PluginManifest
	if err := json.Unmarshal(mf, &manifest); err != nil {
		return fmt.Errorf("parsing plugin.json: %w", err)
	}
	if manifest.ID != id {
		return fmt.Errorf("plugin ID mismatch: directory %q, manifest %q", id, manifest.ID)
	}

	src, err := os.ReadFile(filepath.Join(dir, "main.tengo"))
	if err != nil {
		return fmt.Errorf("reading main.tengo: %w", err)
	}

	meta, compiled, err := e.compilePlugin(id, src)
	if err != nil {
		return err
	}

	meta.Name = manifest.Name
	meta.Author = manifest.Author
	meta.Version = manifest.Version
	meta.APIVersion = manifest.APIVersion
	meta.Description = manifest.Description
	meta.Enabled = !e.disabled[id]

	// Load extra files from plugin directory as __files__ global
	files := make(map[string]interface{})
	entries, err := os.ReadDir(dir)
	if err == nil {
		for _, entry := range entries {
			name := entry.Name()
			if name == "plugin.json" || name == "main.tengo" || entry.IsDir() {
				continue
			}
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err == nil {
				files[name] = string(data)
			}
		}
	}
	if len(files) > 0 {
		compiled.Set("__files__", files)
	}

	e.mu.Lock()
	e.plugins[id] = &PluginInstance{Meta: *meta, Compiled: compiled}
	e.mu.Unlock()
	return nil
}

func (e *Engine) registerFailed(id, errMsg string) {
	e.mu.Lock()
	e.plugins[id] = &PluginInstance{
		Meta: PluginMeta{
			ID:      id,
			Name:    id,
			Error:   errMsg,
			Enabled: !e.disabled[id],
		},
	}
	e.mu.Unlock()
}

func (e *Engine) Load(id string) error {
	path := filepath.Join(e.dir, id+".tengo")
	src, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading plugin file: %w", err)
	}

	meta, compiled, err := e.compilePlugin(id, src)
	if err != nil {
		return err
	}

	meta.Enabled = !e.disabled[id]

	e.mu.Lock()
	e.plugins[id] = &PluginInstance{Meta: *meta, Compiled: compiled}
	e.mu.Unlock()
	return nil
}

// RegisterPlugin compiles source and registers the plugin without touching disk.
func (e *Engine) RegisterPlugin(id string, src []byte) error {
	meta, compiled, err := e.compilePlugin(id, src)
	if err != nil {
		return err
	}

	meta.Enabled = !e.disabled[id]

	e.mu.Lock()
	e.plugins[id] = &PluginInstance{Meta: *meta, Compiled: compiled}
	e.mu.Unlock()
	return nil
}

func (e *Engine) compilePlugin(id string, src []byte) (*PluginMeta, *tengo.Compiled, error) {
	script := tengo.NewScript(src)
	script.SetImports(e.mods)
	script.SetMaxAllocs(-1)

	// Add default globals so plugins can optionally use action/args dispatch
	if err := script.Add("action", ""); err != nil {
		return nil, nil, err
	}
	if err := script.Add("args", map[string]interface{}{}); err != nil {
		return nil, nil, err
	}
	if err := script.Add("__files__", map[string]interface{}{}); err != nil {
		return nil, nil, err
	}

	compiled, err := script.Compile()
	if err != nil {
		return nil, nil, fmt.Errorf("compile error: %w", err)
	}

	// Run registration so the plugin can set up schemas and populate globals
	if err := compiled.Set("action", "register"); err == nil {
		_ = compiled.Run()
	}

	meta := e.readMeta(id, compiled)
	return meta, compiled, nil
}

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

func (e *Engine) List() []*PluginInstance {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]*PluginInstance, 0, len(e.plugins))
	for _, p := range e.plugins {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Meta.ID < out[j].Meta.ID
	})
	return out
}

func (e *Engine) Get(id string) *PluginInstance {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.plugins[id]
}

func (e *Engine) Invoke(pluginID string, args map[string]interface{}) (interface{}, error) {
	p := e.Get(pluginID)
	if p == nil {
		return nil, fmt.Errorf("plugin not found: %s", pluginID)
	}
	if !p.Meta.Enabled {
		return nil, fmt.Errorf("plugin %s is disabled", pluginID)
	}
	if p.Meta.Error != "" {
		return nil, fmt.Errorf("plugin %s has error: %s", pluginID, p.Meta.Error)
	}
	if p.Compiled == nil {
		return nil, fmt.Errorf("plugin %s not compiled", pluginID)
	}

	compiled := p.Compiled.Clone()
	if err := compiled.Set("action", "invoke"); err != nil {
		return nil, fmt.Errorf("setting action: %w", err)
	}
	if err := compiled.Set("args", args); err != nil {
		return nil, fmt.Errorf("setting args: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := compiled.RunContext(ctx); err != nil {
		return nil, fmt.Errorf("running plugin: %w", err)
	}

	result := compiled.Get("result")
	if result == nil || result.IsUndefined() {
		return nil, nil
	}
	return result.Value(), nil
}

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
