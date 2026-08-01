package plugin

import (
	"archive/zip"
	"bytes"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidatePluginID(t *testing.T) {
	for _, id := range []string{"../outside", `..\outside`, ".", "", "plugin/name"} {
		if err := validatePluginID(id); err == nil {
			t.Errorf("validatePluginID(%q) accepted unsafe ID", id)
		}
	}
	for _, id := range []string{"net.grimdork.example", "plugin-1", "plugin_1"} {
		if err := validatePluginID(id); err != nil {
			t.Errorf("validatePluginID(%q): %v", id, err)
		}
	}
}

func TestExtractPluginRejectsTraversal(t *testing.T) {
	var data bytes.Buffer
	zw := zip.NewWriter(&data)
	for _, name := range []string{"test/../outside.txt", "test/\\outside.txt"} {
		f, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte("no")); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	e := &Engine{dir: dir}
	if _, err := e.extractPlugin("test", data.Bytes()); err == nil {
		t.Fatal("expected traversal archive to be rejected")
	}
	if _, err := os.Stat(filepath.Join(dir, "outside.txt")); !os.IsNotExist(err) {
		t.Fatalf("archive wrote outside destination: %v", err)
	}
}

func TestPackagePluginRejectsOutsideSource(t *testing.T) {
	root := t.TempDir()
	e := &Engine{dir: filepath.Join(root, "plugins")}
	if _, err := e.PackagePlugin(t.TempDir(), "", &PackageOpts{ID: "test"}); err == nil || !strings.Contains(err.Error(), "inside the plugin directory") {
		t.Fatalf("expected source containment error, got %v", err)
	}
}

func TestIsPrivateIPRejectsReservedIPv6(t *testing.T) {
	for _, address := range []string{"::1", "fc00::1", "fe80::1", "2001:db8::1", "::"} {
		if !isPrivateIP(parseIP(t, address)) {
			t.Errorf("isPrivateIP(%q) accepted reserved address", address)
		}
	}
}

func parseIP(t *testing.T, address string) net.IP {
	t.Helper()
	var ip = net.ParseIP(address)
	if ip == nil {
		t.Fatalf("invalid test address %q", address)
	}
	return ip
}
