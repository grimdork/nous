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
	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/database"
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
	EditorButtons  []EditorButton     `json:"editor_buttons,omitempty"`
	Filters        []FilterDef        `json:"filters,omitempty"`
	Triggers       []TriggerDef       `json:"triggers,omitempty"`
	AdminTools     []AdminTool        `json:"admin_tools,omitempty"`
	PageTypes      []PageType         `json:"page_types,omitempty"`
	SidebarWidgets []SidebarWidget    `json:"sidebar_widgets,omitempty"`
	PluginHandlers []PluginHandlerDef `json:"plugin_handlers,omitempty"`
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
	version       string // Nous version for API compatibility checks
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
			if err := validatePluginID(id); err != nil {
				continue
			}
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
		if err := validatePluginID(id); err != nil {
			continue
		}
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
	if err := validatePluginID(id); err != nil {
		return err
	}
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
	if err := validatePluginID(id); err != nil {
		return err
	}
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
	if err := validatePluginID(id); err != nil {
		return err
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

func (e *Engine) compilePlugin(id string, src []byte) (*PluginMeta, *tengo.Compiled, error) {
	script := tengo.NewScript(src)
	mods := tengo.NewModuleMap()
	mods.AddBuiltinModule("db", dbModule(e.db, e.cfg, id))
	mods.AddBuiltinModule("log", logModule())
	mods.AddBuiltinModule("util", utilModule())
	mods.AddBuiltinModule("schema", schemaModule(e.db, id))
	mods.AddBuiltinModule("text", textModule())
	script.SetImports(mods)
	script.SetMaxAllocs(1_000_000)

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
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := compiled.RunContext(ctx); err != nil {
			fx.Flogln(os.Stderr, "plugin registration error: {}", err)
		}
	}

	meta := e.readMeta(id, compiled)
	return meta, compiled, nil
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
