package config

import (
	"os"
	"strings"
	"testing"
)

func TestLoadAllValues(t *testing.T) {
	cfg := Load(8080, "0.0.0.0", "postgres://localhost/db", "/data", "/admin/", "My Site", 60, true, true, true, true)
	if cfg.Port != 8080 {
		t.Fatalf("expected port 8080, got %d", cfg.Port)
	}
	if cfg.Host != "0.0.0.0" {
		t.Fatalf("expected host 0.0.0.0, got %s", cfg.Host)
	}
	if cfg.DSN != "postgres://localhost/db" {
		t.Fatalf("expected DSN, got %s", cfg.DSN)
	}
	if cfg.DataDir != "/data" {
		t.Fatalf("expected /data, got %s", cfg.DataDir)
	}
	if cfg.AdminPath != "/admin/" {
		t.Fatalf("expected /admin/, got %s", cfg.AdminPath)
	}
	if cfg.SessionTTL != 60 {
		t.Fatalf("expected TTL 60, got %d", cfg.SessionTTL)
	}
	if !cfg.SecureCookies {
		t.Fatal("expected SecureCookies true")
	}
	if !cfg.SingleSite {
		t.Fatal("expected SingleSite true")
	}
	if !cfg.Verbose {
		t.Fatal("expected Verbose true")
	}
	if !cfg.DevMode {
		t.Fatal("expected DevMode true")
	}
	if cfg.DefaultSite.Name != "My Site" {
		t.Fatalf("expected 'My Site', got %s", cfg.DefaultSite.Name)
	}
}

func TestLoadDefaults(t *testing.T) {
	cfg := Load(0, "", "", "", "", "", 0, false, false, false, false)
	if cfg.Host != "127.0.0.1" {
		t.Fatalf("expected default host 127.0.0.1, got %s", cfg.Host)
	}
	if cfg.Port != 62208 {
		t.Fatalf("expected default port 62208, got %d", cfg.Port)
	}
	if cfg.AdminPath != "/_admin/" {
		t.Fatalf("expected default admin path /_admin/, got %s", cfg.AdminPath)
	}
	if cfg.SessionTTL != 1440 {
		t.Fatalf("expected default TTL 1440, got %d", cfg.SessionTTL)
	}
	if cfg.DefaultSite.Name != "My Site" {
		t.Fatalf("expected default site name 'My Site', got %s", cfg.DefaultSite.Name)
	}
	if cfg.DSN != "" {
		t.Fatalf("expected empty DSN, got %s", cfg.DSN)
	}
	if cfg.DataDir != "" {
		t.Fatalf("expected empty DataDir, got %s", cfg.DataDir)
	}
}

func TestLoadAdminPathAddsTrailingSlash(t *testing.T) {
	cfg := Load(0, "", "", "", "/admin", "", 0, false, false, false, false)
	if !strings.HasSuffix(cfg.AdminPath, "/") {
		t.Fatalf("expected trailing slash on AdminPath, got %s", cfg.AdminPath)
	}
	if cfg.AdminPath != "/admin/" {
		t.Fatalf("expected /admin/, got %s", cfg.AdminPath)
	}
}

func TestLoadAdminPathEmpty(t *testing.T) {
	cfg := Load(0, "", "", "", "", "", 0, false, false, false, false)
	if cfg.AdminPath != "/_admin/" {
		t.Fatalf("expected default /_admin/, got %s", cfg.AdminPath)
	}
}

func TestListenAddr(t *testing.T) {
	cfg := Load(9090, "10.0.0.1", "", "", "", "", 0, false, false, false, false)
	addr := cfg.ListenAddr()
	if addr != "10.0.0.1:9090" {
		t.Fatalf("expected 10.0.0.1:9090, got %s", addr)
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	os.Setenv("NOUS_HOST", "192.168.1.1")
	os.Setenv("NOUS_PORT", "7000")
	os.Setenv("NOUS_DSN", "sqlite:///tmp/test.db")
	os.Setenv("NOUS_DATA", "/tmp/data")
	os.Setenv("NOUS_ADMIN_PATH", "/admin/")
	os.Setenv("NOUS_SESSION_TTL", "30")
	os.Setenv("NOUS_SITE_NAME", "Test Site")
	defer func() {
		os.Unsetenv("NOUS_HOST")
		os.Unsetenv("NOUS_PORT")
		os.Unsetenv("NOUS_DSN")
		os.Unsetenv("NOUS_DATA")
		os.Unsetenv("NOUS_ADMIN_PATH")
		os.Unsetenv("NOUS_SESSION_TTL")
		os.Unsetenv("NOUS_SITE_NAME")
	}()

	cfg := Load(0, "", "", "", "", "", 0, false, false, false, false)
	if cfg.Host != "192.168.1.1" {
		t.Fatalf("expected env host 192.168.1.1, got %s", cfg.Host)
	}
	if cfg.Port != 7000 {
		t.Fatalf("expected env port 7000, got %d", cfg.Port)
	}
	if cfg.DSN != "sqlite:///tmp/test.db" {
		t.Fatalf("expected env DSN, got %s", cfg.DSN)
	}
	if cfg.DataDir != "/tmp/data" {
		t.Fatalf("expected env data dir /tmp/data, got %s", cfg.DataDir)
	}
	if cfg.AdminPath != "/admin/" {
		t.Fatalf("expected /admin/, got %s", cfg.AdminPath)
	}
	if cfg.SessionTTL != 30 {
		t.Fatalf("expected TTL 30, got %d", cfg.SessionTTL)
	}
	if cfg.DefaultSite.Name != "Test Site" {
		t.Fatalf("expected 'Test Site', got %s", cfg.DefaultSite.Name)
	}
}

func TestLoadExplicitOverridesEnv(t *testing.T) {
	os.Setenv("NOUS_HOST", "from-env")
	os.Setenv("NOUS_PORT", "9999")
	defer func() {
		os.Unsetenv("NOUS_HOST")
		os.Unsetenv("NOUS_PORT")
	}()

	cfg := Load(8080, "from-arg", "", "", "", "", 0, false, false, false, false)
	if cfg.Host != "from-arg" {
		t.Fatalf("expected arg host 'from-arg' to override env, got %s", cfg.Host)
	}
	if cfg.Port != 8080 {
		t.Fatalf("expected arg port 8080 to override env, got %d", cfg.Port)
	}
}
