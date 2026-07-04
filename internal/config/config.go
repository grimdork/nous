package config

import (
	"strconv"
	"strings"

	"github.com/grimdork/climate/env"
	"github.com/grimdork/nous/internal/models"
)

type Config struct {
	Host          string
	Port          int
	DSN           string
	DataDir       string
	AdminPath     string
	SessionTTL    int
	SecureCookies bool
	SingleSite    bool
	Verbose       bool
	DevMode       bool
	DefaultSite   models.Site
}

func Load(port int, host, dsn, dataDir, adminPath, defaultSiteName string, sessionTTL int, secureCookies, singleSite, verbose, dev bool) *Config {
	if dsn == "" {
		dsn = env.Get("NOUS_DSN", "")
	}
	if dataDir == "" {
		dataDir = env.Get("NOUS_DATA", "")
	}
	if host == "" {
		host = env.Get("NOUS_HOST", "127.0.0.1")
	}
	if port == 0 {
		port = int(env.GetInt("NOUS_PORT", 62208))
	}
	if adminPath == "" {
		adminPath = env.Get("NOUS_ADMIN_PATH", "/_admin/")
	}
	if adminPath != "" && !strings.HasSuffix(adminPath, "/") {
		adminPath += "/"
	}
	if sessionTTL == 0 {
		sessionTTL = int(env.GetInt("NOUS_SESSION_TTL", 1440))
	}
	if defaultSiteName == "" {
		defaultSiteName = env.Get("NOUS_SITE_NAME", "My Site")
	}

	cfg := &Config{
		Host:          host,
		Port:          port,
		DSN:           dsn,
		DataDir:       dataDir,
		AdminPath:     adminPath,
		SessionTTL:    sessionTTL,
		SecureCookies: secureCookies,
		SingleSite:    singleSite,
		Verbose:       verbose,
		DevMode:       dev,
		DefaultSite: models.Site{
			Name: defaultSiteName,
		},
	}

	return cfg
}

func (cfg *Config) ListenAddr() string {
	return cfg.Host + ":" + strconv.Itoa(cfg.Port)
}
