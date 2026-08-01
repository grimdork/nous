package plugin

import (
	"archive/zip"
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type PackageOpts struct {
	ID          string
	Name        string
	Author      string
	Version     string
	APIVersion  string
	Description string
}

type PackageResult struct {
	ZIP      []byte
	SHA512   string
	Manifest RemoteManifest
}

func (e *Engine) PackagePlugin(srcDir, outputDir string, opts *PackageOpts) (*PackageResult, error) {
	if opts == nil {
		return nil, fmt.Errorf("package options are required")
	}
	if err := validatePluginID(opts.ID); err != nil {
		return nil, err
	}
	srcAbs, err := filepath.Abs(srcDir)
	if err != nil || !pathWithin(e.dir, srcAbs) {
		return nil, fmt.Errorf("source directory must be inside the plugin directory")
	}
	if resolved, err := filepath.EvalSymlinks(srcAbs); err != nil || !pathWithin(e.dir, resolved) {
		return nil, fmt.Errorf("source directory must be inside the plugin directory")
	}
	if outputDir != "" {
		outputAbs, err := filepath.Abs(outputDir)
		if err != nil || !pathWithin(filepath.Join(e.dir, "packages"), outputAbs) {
			return nil, fmt.Errorf("output directory must be inside the plugin package directory")
		}
	}
	srcDir = srcAbs
	srcPath := filepath.Join(srcDir, "main.tengo")
	src, err := os.ReadFile(srcPath)
	if err != nil {
		return nil, fmt.Errorf("reading main.tengo: %w", err)
	}

	// Read existing plugin.json from source directory if present
	var srcManifest *PluginManifest
	if mfData, err := os.ReadFile(filepath.Join(srcDir, "plugin.json")); err == nil {
		var mf PluginManifest
		if err := json.Unmarshal(mfData, &mf); err == nil {
			srcManifest = &mf
		}
	}
	if srcManifest == nil {
		srcManifest = &PluginManifest{}
	}

	meta, _, err := e.compilePlugin(opts.ID, src)
	if err != nil {
		return nil, fmt.Errorf("compiling plugin: %w", err)
	}

	// Precedence: opts (user-provided) > srcManifest (from plugin.json) > meta (Tengo globals)
	id := firstNonEmpty(opts.ID, srcManifest.ID, meta.ID)
	name := firstNonEmpty(opts.Name, srcManifest.Name, meta.Name)
	author := firstNonEmpty(opts.Author, srcManifest.Author, meta.Author)
	version := firstNonEmpty(opts.Version, srcManifest.Version, meta.Version)
	apiVersion := firstNonEmpty(opts.APIVersion, srcManifest.APIVersion, meta.APIVersion)
	desc := firstNonEmpty(opts.Description, srcManifest.Description, meta.Description)

	manifest := PluginManifest{
		ID:          id,
		Name:        name,
		Author:      author,
		Version:     version,
		APIVersion:  apiVersion,
		Description: desc,
	}
	if err := validatePluginID(id); err != nil {
		return nil, err
	}
	if version == "" || strings.ContainsAny(version, `/\\`) || version == "." || version == ".." {
		return nil, fmt.Errorf("invalid plugin version: %q", version)
	}

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)

	dirPrefix := id + "/"

	// Walk the source directory and add all files
	if err := filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symbolic links are not allowed: %s", path)
		}
		if !pathWithin(srcAbs, path) {
			return fmt.Errorf("source path escapes source directory: %s", path)
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := zw.Create(dirPrefix + rel)
		if err != nil {
			return err
		}
		if _, err := f.Write(data); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("packaging source: %w", err)
	}

	// Overwrite plugin.json with the updated manifest (last entry wins)
	mfJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshalling manifest: %w", err)
	}
	f, err := zw.Create(dirPrefix + "plugin.json")
	if err != nil {
		return nil, fmt.Errorf("creating plugin.json in zip: %w", err)
	}
	if _, err := f.Write(mfJSON); err != nil {
		return nil, fmt.Errorf("writing plugin.json: %w", err)
	}

	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("closing zip: %w", err)
	}

	zipData := zipBuf.Bytes()
	h := sha512.Sum512(zipData)
	hashHex := hex.EncodeToString(h[:])

	if outputDir != "" {
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return nil, fmt.Errorf("creating output dir: %w", err)
		}

		zipName := id + "-" + version + ".zip"
		if err := os.WriteFile(filepath.Join(outputDir, zipName), zipData, 0644); err != nil {
			return nil, fmt.Errorf("writing zip: %w", err)
		}

		remoteManifest := RemoteManifest{
			ID:          id,
			Name:        name,
			Author:      author,
			Version:     version,
			APIVersion:  apiVersion,
			Description: desc,
			SHA512:      hashHex,
			Archive:     zipName,
		}

		rmJSON, err := json.MarshalIndent(remoteManifest, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("marshalling remote manifest: %w", err)
		}
		if err := os.WriteFile(filepath.Join(outputDir, id+".json"), rmJSON, 0644); err != nil {
			return nil, fmt.Errorf("writing remote manifest: %w", err)
		}
	}

	return &PackageResult{
		ZIP:    zipData,
		SHA512: hashHex,
		Manifest: RemoteManifest{
			ID:          id,
			Name:        name,
			Author:      author,
			Version:     version,
			APIVersion:  apiVersion,
			Description: desc,
			SHA512:      hashHex,
			Archive:     id + "-" + version + ".zip",
		},
	}, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
