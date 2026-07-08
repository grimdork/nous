package main

import (
	"os"
	"strings"

	"github.com/grimdork/climate/arg"
	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/cmd"
	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/database"
)

func versionString() string {
	v := version
	if commit != "" && version == commit {
		v = "dev-" + commit
	} else if commit != "" {
		v += " (" + commit + ")"
	}
	if dirty != "" {
		v += " (dirty)"
	}
	if date != "" {
		v += " " + date
	}
	return v
}

func main() {
	opt := arg.New("nous", "CMS and blogging platform")
	opt.SetDefaultHelp(true)

	opt.SetOption("", "", "db", "Database DSN (env: NOUS_DSN)", "", false, arg.VarString, nil)
	opt.SetOption("", "p", "port", "Listen port (env: NOUS_PORT)", 62208, false, arg.VarInt, nil)
	opt.SetOption("", "", "host", "Listen host (env: NOUS_HOST)", "127.0.0.1", false, arg.VarString, nil)
	opt.SetOption("", "", "data", "Data directory (env: NOUS_DATA)", "", false, arg.VarString, nil)
	opt.SetOption("", "", "admin-path", "Admin panel path (env: NOUS_ADMIN_PATH)", "", false, arg.VarString, nil)
	opt.SetOption("", "", "session-ttl", "Session TTL in minutes (env: NOUS_SESSION_TTL)", 1440, false, arg.VarInt, nil)
	opt.SetOption("", "", "site-name", "Default site name (env: NOUS_SITE_NAME)", "My Site", false, arg.VarString, nil)
	opt.SetOption("", "", "secure-cookies", "Set Secure flag on session and CSRF cookies (env: NOUS_SECURE_COOKIES)", "false", false, arg.VarBool, nil)
	opt.SetOption("", "", "single-site", "Disable multisite features (env: NOUS_SINGLE_SITE)", "false", false, arg.VarBool, nil)
	opt.SetOption("", "C", "create-user", "Create user (format: email:password:role)", "", false, arg.VarString, nil)
	opt.SetFlag("", "", "dev", "Development mode (live templates, verbose)")
	opt.SetFlag("", "v", "verbose", "Verbose output")
	opt.SetFlag("", "", "version", "Show version information")
	opt.ParseEnvironment("NOUS", ",")

	if err := opt.Parse(os.Args[1:]); err != nil {
		if err != arg.ErrNoArgs {
			fx.Fprintln(os.Stderr, "{danger}Error:{reset} {}", err)
			os.Exit(2)
		}
	}

	if opt.GetBool("help") {
		opt.PrintHelp()
		return
	}

	if opt.GetBool("version") {
		fx.Println("{}", versionString())
		return
	}

	if userSpec := opt.GetString("create-user"); userSpec != "" {
		parts := strings.SplitN(userSpec, ":", 4)
		if len(parts) < 2 {
			fx.Fprintln(os.Stderr, "{danger}Error:{reset} --create-user requires email:password[:role[:display_name]]")
			os.Exit(2)
		}
		email := parts[0]
		password := parts[1]
		role := "contributor"
		displayName := ""
		if len(parts) > 2 {
			role = parts[2]
		}
		if len(parts) > 3 {
			displayName = parts[3]
		}
		if displayName == "" {
			displayName = email
		}
		if err := cmd.CreateUser(email, password, role, displayName, opt.GetString("db")); err != nil {
			fx.Fprintln(os.Stderr, "{danger}Error:{reset} {}", err)
			os.Exit(1)
		}
		return
	}

	dsn := opt.GetString("db")
	if dsn == "" {
		dsn = os.Getenv("NOUS_DSN")
	}
	if dsn == "" {
		fx.Fprintln(os.Stderr, "{danger}Error:{reset} --db flag or NOUS_DSN env var is required")
		os.Exit(2)
	}

	dataDir := opt.GetString("data")
	if dataDir == "" {
		dataDir = os.Getenv("NOUS_DATA")
	}
	if dataDir == "" {
		fx.Fprintln(os.Stderr, "{danger}Error:{reset} --data flag or NOUS_DATA env var is required")
		os.Exit(2)
	}

	port := opt.GetInt("port")
	host := opt.GetString("host")
	adminPath := opt.GetString("admin-path")
	siteName := opt.GetString("site-name")
	sessionTTL := opt.GetInt("session-ttl")
	secureCookies := opt.GetBool("secure-cookies")
	singleSite := opt.GetBool("single-site")

	cfg := config.Load(port, host, dsn, dataDir, adminPath, siteName, sessionTTL,
		secureCookies, singleSite, opt.GetBool("verbose"), opt.GetBool("dev"))

	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		fx.Fprintln(os.Stderr, "{danger}Error:{reset} creating data directory: {}", err)
		os.Exit(1)
	}

	db, err := database.Open(cfg.DSN)
	if err != nil {
		fx.Fprintln(os.Stderr, "{danger}Error:{reset} {}", err)
		os.Exit(1)
	}
	defer db.Close()

	fx.Fprintln(os.Stderr, "{info}Running migrations...{reset}")
	if err := db.RunMigrations(); err != nil {
		fx.Fprintln(os.Stderr, "{danger}Error:{reset} {}", err)
		os.Exit(1)
	}
	fx.Fprintln(os.Stderr, "{info}Migrations complete{reset}")

	fx.Fprintln(os.Stderr, "{success}Nous{reset} {} starting on {}:{}", versionString(), cfg.Host, cfg.Port)
	sites, err := db.ListSites()
	if err == nil {
		for _, s := range sites {
			if s.Domain != "" {
				fx.Fprintln(os.Stderr, "  {info}Site{reset} \"{}\" → http://{}", s.Name, s.Domain)
			} else {
				fx.Fprintln(os.Stderr, "  {info}Site{reset} \"{}\" → http://{}:{}", s.Name, cfg.Host, cfg.Port)
			}
		}
	}

	if err := cmd.Serve(cfg, db, version); err != nil {
		fx.Fprintln(os.Stderr, "{danger}Error:{reset} {}", err)
		os.Exit(1)
	}
}
