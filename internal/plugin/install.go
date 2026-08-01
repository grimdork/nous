package plugin

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	urlpkg "net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

type InstallResult struct {
	ID      string
	Version string
}

const (
	maxPluginDownload = 50 << 20
	maxPluginFiles    = 1000
	maxPluginFileSize = 10 << 20
	maxPluginExpanded = 100 << 20
)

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
	if err := validatePluginID(id); err != nil {
		return err
	}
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
	if err := validatePluginID(id); err != nil {
		return nil, err
	}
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
	if rm.ID != id {
		return nil, fmt.Errorf("update manifest ID %q does not match plugin %q", rm.ID, id)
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
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsMulticast() {
		return true
	}
	if ip.To4() == nil && len(ip) == net.IPv6len && ip[0] == 0x20 && ip[1] == 0x01 && ip[2] == 0x0d && ip[3] == 0xb8 {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 0 || ip4[0] == 10 || ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 || ip4[0] == 127 || ip4[0] == 169 && ip4[1] == 254 || ip4[0] == 192 && ip4[1] == 0 && ip4[2] == 2 || ip4[0] == 192 && ip4[1] == 168 || ip4[0] == 198 && ip4[1] >= 18 && ip4[1] <= 19 || ip4[0] == 198 && ip4[1] == 51 && ip4[2] == 100 || ip4[0] == 203 && ip4[1] == 0 && ip4[2] == 113 || ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31 || ip4[0] == 224 || ip4[0] >= 240 {
			return true
		}
	}
	return false
}

func safeHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
				host, port, err := net.SplitHostPort(address)
				if err != nil {
					return nil, err
				}
				ips, err := net.LookupIP(host)
				if err != nil {
					return nil, err
				}
				for _, ip := range ips {
					if isPrivateIP(ip) {
						return nil, fmt.Errorf("reserved IP address %s is not allowed", ip)
					}
				}
				for _, ip := range ips {
					conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
					if err == nil {
						return conn, nil
					}
				}
				return nil, fmt.Errorf("could not connect to %s", host)
			},
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			if err := validateRemoteURL(req.URL.String()); err != nil {
				return err
			}
			return nil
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
	if err := validatePluginID(rm.ID); err != nil {
		return nil, err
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
	parsed, err := urlpkg.Parse(url)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if err := validateRemoteURL(parsed.String()); err != nil {
		return nil, err
	}
	resp, err := safeHTTPClient().Get(url)
	if err != nil {
		return nil, fmt.Errorf("downloading %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading %s: HTTP %d", url, resp.StatusCode)
	}
	if resp.ContentLength > maxPluginDownload {
		return nil, fmt.Errorf("response exceeds %d bytes", maxPluginDownload)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxPluginDownload+1))
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if len(data) > maxPluginDownload {
		return nil, fmt.Errorf("response exceeds %d bytes", maxPluginDownload)
	}
	return data, nil
}

func validateRemoteURL(raw string) error {
	u, err := urlpkg.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return fmt.Errorf("URL must use HTTPS without credentials: %s", raw)
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("URL has no host: %s", raw)
	}
	ips, err := net.LookupIP(host)
	if err != nil {
		return fmt.Errorf("resolving URL host: %w", err)
	}
	for _, ip := range ips {
		if isPrivateIP(ip) {
			return fmt.Errorf("reserved IP address %s is not allowed", ip)
		}
	}
	return nil
}

func (e *Engine) extractPlugin(id string, zipData []byte) (*InstalledPlugin, error) {
	if err := validatePluginID(id); err != nil {
		return nil, err
	}
	zr, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("reading zip: %w", err)
	}

	dirPrefix := id + "/"
	destDir := filepath.Join(e.dir, id)
	if len(zr.File) > maxPluginFiles {
		return nil, fmt.Errorf("archive contains too many files")
	}
	expanded := int64(0)

	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, dirPrefix) {
			continue
		}
		relPath := strings.TrimPrefix(f.Name, dirPrefix)
		if relPath == "" {
			continue
		}
		if strings.Contains(relPath, `\`) || filepath.IsAbs(filepath.FromSlash(relPath)) {
			return nil, fmt.Errorf("unsafe path in zip: %q", f.Name)
		}
		fullPath := filepath.Join(destDir, filepath.FromSlash(relPath))
		if !pathWithin(destDir, fullPath) || f.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("unsafe path in zip: %q", f.Name)
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(fullPath, 0755); err != nil {
				return nil, fmt.Errorf("creating dir %s: %w", relPath, err)
			}
			continue
		}
		if f.UncompressedSize64 > maxPluginFileSize || expanded+int64(f.UncompressedSize64) > maxPluginExpanded {
			return nil, fmt.Errorf("plugin archive is too large")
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

		written, err := io.CopyN(out, rc, maxPluginFileSize+1)
		if err != nil && err != io.EOF {
			rc.Close()
			out.Close()
			return nil, fmt.Errorf("writing %s: %w", relPath, err)
		}
		if written > maxPluginFileSize {
			rc.Close()
			out.Close()
			return nil, fmt.Errorf("plugin file %s is too large", relPath)
		}
		expanded += written

		rc.Close()
		out.Close()
	}

	return &InstalledPlugin{
		Manifest: PluginManifest{ID: id},
		Dir:      destDir,
	}, nil
}

func (e *Engine) readLocalManifest(id string) (*PluginManifest, error) {
	if err := validatePluginID(id); err != nil {
		return nil, err
	}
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
	if err := validatePluginID(id); err != nil {
		return err
	}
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
