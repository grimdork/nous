package plugin

import (
	"archive/zip"
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/mod/semver"
)

type InstallResult struct {
	ID      string
	Version string
}

func (e *Engine) Install(manifestURL string) (*InstallResult, error) {
	rm, err := e.fetchRemoteManifest(manifestURL)
	if err != nil {
		return nil, fmt.Errorf("fetching manifest: %w", err)
	}

	if !semver.IsValid(rm.APIVersion) {
		return nil, fmt.Errorf("invalid api_version in manifest: %q", rm.APIVersion)
	}
	if semver.Compare(rm.APIVersion, e.version) > 0 {
		return nil, fmt.Errorf("plugin requires Nous %s, running %s", rm.APIVersion, e.version)
	}

	zipData, err := e.downloadFile(rm.Archive)
	if err != nil {
		return nil, fmt.Errorf("downloading archive: %w", err)
	}

	h := sha512.Sum512(zipData)
	if hex.EncodeToString(h[:]) != rm.SHA512 {
		return nil, fmt.Errorf("SHA512 mismatch: expected %s, got %s", rm.SHA512, hex.EncodeToString(h[:]))
	}

	if _, err := e.extractPlugin(rm.ID, zipData); err != nil {
		return nil, fmt.Errorf("extracting plugin: %w", err)
	}

	localManifest := PluginManifest{
		ID:          rm.ID,
		Name:        rm.Name,
		Author:      rm.Author,
		Version:     rm.Version,
		APIVersion:  rm.APIVersion,
		Description: rm.Description,
		SHA512:      rm.SHA512,
		ArchiveURL:  rm.Archive,
		ManifestURL: manifestURL,
	}

	if err := e.writeLocalManifest(rm.ID, &localManifest); err != nil {
		return nil, fmt.Errorf("writing local manifest: %w", err)
	}

	if err := e.LoadDir(rm.ID); err != nil {
		return nil, fmt.Errorf("loading installed plugin: %w", err)
	}

	return &InstallResult{
		ID:      rm.ID,
		Version: rm.Version,
	}, nil
}

func (e *Engine) Uninstall(id string) error {
	p := e.Get(id)
	if p == nil {
		return fmt.Errorf("plugin not found: %s", id)
	}

	dir := filepath.Join(e.dir, id)
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("removing plugin dir: %w", err)
	}

	e.mu.Lock()
	delete(e.plugins, id)
	e.mu.Unlock()
	return nil
}

func (e *Engine) Update(id string) (*InstallResult, error) {
	manifest, err := e.readLocalManifest(id)
	if err != nil {
		return nil, fmt.Errorf("reading local manifest: %w", err)
	}
	if manifest.ManifestURL == "" {
		return nil, fmt.Errorf("plugin %q has no manifest_url, cannot check for updates", id)
	}

	rm, err := e.fetchRemoteManifest(manifest.ManifestURL)
	if err != nil {
		return nil, fmt.Errorf("fetching remote manifest: %w", err)
	}

	if semver.Compare(rm.Version, manifest.Version) <= 0 {
		return nil, fmt.Errorf("no update available: %s is latest", manifest.Version)
	}

	if !semver.IsValid(rm.APIVersion) {
		return nil, fmt.Errorf("invalid api_version in manifest: %q", rm.APIVersion)
	}
	if semver.Compare(rm.APIVersion, e.version) > 0 {
		return nil, fmt.Errorf("updated plugin requires Nous %s, running %s", rm.APIVersion, e.version)
	}

	zipData, err := e.downloadFile(rm.Archive)
	if err != nil {
		return nil, fmt.Errorf("downloading archive: %w", err)
	}

	h := sha512.Sum512(zipData)
	if hex.EncodeToString(h[:]) != rm.SHA512 {
		return nil, fmt.Errorf("SHA512 mismatch: expected %s, got %s", rm.SHA512, hex.EncodeToString(h[:]))
	}

	oldDir := filepath.Join(e.dir, id)
	if err := os.RemoveAll(oldDir); err != nil {
		return nil, fmt.Errorf("removing old plugin dir: %w", err)
	}

	if _, err := e.extractPlugin(rm.ID, zipData); err != nil {
		return nil, fmt.Errorf("extracting plugin: %w", err)
	}

	localManifest := PluginManifest{
		ID:          rm.ID,
		Name:        rm.Name,
		Author:      rm.Author,
		Version:     rm.Version,
		APIVersion:  rm.APIVersion,
		Description: rm.Description,
		SHA512:      rm.SHA512,
		ArchiveURL:  rm.Archive,
		ManifestURL: manifest.ManifestURL,
	}
	if err := e.writeLocalManifest(rm.ID, &localManifest); err != nil {
		return nil, fmt.Errorf("writing local manifest: %w", err)
	}

	e.mu.Lock()
	delete(e.plugins, id)
	e.mu.Unlock()

	if err := e.LoadDir(rm.ID); err != nil {
		return nil, fmt.Errorf("loading updated plugin: %w", err)
	}

	return &InstallResult{
		ID:      rm.ID,
		Version: rm.Version,
	}, nil
}

type UpdateAvailable struct {
	ID        string
	Name      string
	Current   string
	Available string
}

func (e *Engine) CheckUpdates() []UpdateAvailable {
	var updates []UpdateAvailable

	e.mu.RLock()
	ids := make([]string, 0, len(e.plugins))
	for id := range e.plugins {
		ids = append(ids, id)
	}
	e.mu.RUnlock()

	for _, id := range ids {
		manifest, err := e.readLocalManifest(id)
		if err != nil || manifest.ManifestURL == "" {
			continue
		}

		rm, err := e.fetchRemoteManifest(manifest.ManifestURL)
		if err != nil {
			continue
		}

		if semver.Compare(rm.Version, manifest.Version) > 0 {
			updates = append(updates, UpdateAvailable{
				ID:        id,
				Name:      manifest.Name,
				Current:   manifest.Version,
				Available: rm.Version,
			})
		}
	}

	return updates
}

func isPrivateIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 10 || (ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31) || (ip4[0] == 192 && ip4[1] == 168) {
			return true
		}
	}
	return false
}

func safeHTTPClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Control: func(network, address string, c syscall.RawConn) error {
					host, _, err := net.SplitHostPort(address)
					if err != nil {
						return err
					}
					ips, err := net.LookupIP(host)
					if err != nil {
						return err
					}
					for _, ip := range ips {
						if isPrivateIP(ip) {
							return fmt.Errorf("private IP address %s is not allowed", ip)
						}
					}
					return nil
				},
			}).DialContext,
		},
		Timeout: 30 * time.Second,
	}
}

func (e *Engine) fetchRemoteManifest(url string) (*RemoteManifest, error) {
	data, err := e.downloadFile(url)
	if err != nil {
		return nil, err
	}
	var rm RemoteManifest
	if err := json.Unmarshal(data, &rm); err != nil {
		return nil, fmt.Errorf("parsing remote manifest: %w", err)
	}
	if rm.ID == "" {
		return nil, fmt.Errorf("remote manifest missing id")
	}
	if rm.Archive == "" {
		return nil, fmt.Errorf("remote manifest missing archive")
	}
	if rm.SHA512 == "" {
		return nil, fmt.Errorf("remote manifest missing sha512")
	}
	return &rm, nil
}

func (e *Engine) downloadFile(url string) ([]byte, error) {
	if !strings.HasPrefix(url, "https://") {
		return nil, fmt.Errorf("URL must use HTTPS: %s", url)
	}
	resp, err := safeHTTPClient().Get(url)
	if err != nil {
		return nil, fmt.Errorf("downloading %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading %s: HTTP %d", url, resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	return data, nil
}

func (e *Engine) extractPlugin(id string, zipData []byte) (*InstalledPlugin, error) {
	zr, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("reading zip: %w", err)
	}

	dirPrefix := id + "/"
	destDir := filepath.Join(e.dir, id)

	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, dirPrefix) {
			continue
		}
		relPath := strings.TrimPrefix(f.Name, dirPrefix)
		if relPath == "" {
			continue
		}
		fullPath := filepath.Join(destDir, relPath)

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(fullPath, 0755); err != nil {
				return nil, fmt.Errorf("creating dir %s: %w", relPath, err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			return nil, fmt.Errorf("creating dir for %s: %w", relPath, err)
		}

		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("opening %s in zip: %w", f.Name, err)
		}

		out, err := os.Create(fullPath)
		if err != nil {
			rc.Close()
			return nil, fmt.Errorf("creating %s: %w", relPath, err)
		}

		if _, err := io.Copy(out, rc); err != nil {
			rc.Close()
			out.Close()
			return nil, fmt.Errorf("writing %s: %w", relPath, err)
		}

		rc.Close()
		out.Close()
	}

	return &InstalledPlugin{
		Manifest: PluginManifest{ID: id},
		Dir:      destDir,
	}, nil
}

func (e *Engine) readLocalManifest(id string) (*PluginManifest, error) {
	path := filepath.Join(e.dir, id, "plugin.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m PluginManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func (e *Engine) writeLocalManifest(id string, m *PluginManifest) error {
	dir := filepath.Join(e.dir, id)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "plugin.json"), data, 0644)
}
