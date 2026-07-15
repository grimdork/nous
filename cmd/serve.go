package cmd

import (
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/comments"
	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/handlers"
	"github.com/grimdork/nous/internal/plugin"
	"github.com/grimdork/nous/internal/publisher"
	"github.com/grimdork/nous/internal/session"
	"github.com/grimdork/nous/internal/template"
	"github.com/grimdork/nous/templates"
)

func Serve(cfg *config.Config, db *database.DB, nousVersion string) error {
	sessions := session.New(db, cfg.SessionTTL, cfg.SecureCookies)
	defer sessions.Stop()

	tmpl := template.New(templates.Core, cfg.DataDir)
	pub := publisher.New(db, tmpl, cfg.DataDir)

	comm, err := comments.New(db, db.Driver, cfg.DSN)
	if err != nil {
		return err
	}
	defer comm.Close()
	if err := comm.Migrate(http.DefaultClient.Context()); err != nil { // Rough context, will fix later
		return err
	}

	h := handlers.New(cfg, db, sessions, tmpl, pub, comm)

	pe, err := plugin.NewEngine(cfg, db)
	if err != nil {
		return err
	}
	if nousVersion != "" {
		pe.SetVersion(nousVersion)
	}
	if err := pe.LoadAll(); err != nil {
		fx.Flogln(os.Stderr, "plugin load errors: {}", err)
	}
	for _, p := range pe.List() {
		if p.Meta.Error != "" {
			fx.Flogln(os.Stderr, "plugin {} failed: {}", p.Meta.ID, p.Meta.Error)
		} else {
			fx.Flogln(os.Stderr, "plugin {} loaded (v{})", p.Meta.ID, p.Meta.Version)
		}
	}
	h.SetPluginEngine(pe)
	pub.SetPluginEngine(pe)

	blocker := handlers.NewIPBlocker(db)

	mux := http.NewServeMux()
	mux.Handle("/debug/pprof/", http.DefaultServeMux)
	mux.Handle("/debug/pprof/cmdline", http.DefaultServeMux)
	mux.Handle("/debug/pprof/profile", http.DefaultServeMux)
	mux.Handle("/debug/pprof/symbol", http.DefaultServeMux)
	mux.Handle("/debug/pprof/trace", http.DefaultServeMux)
	mux.Handle("/", h)

	var handler http.Handler = mux
	handler = handlers.CSRFMiddleware(handler)
	handler = handlers.EnsureCSRFToken(cfg.SecureCookies)(handler)
	handler = handlers.RateLimitMiddleware(handler)
	handler = blocker.Middleware(handler)
	handler = handlers.SecurityHeadersMiddleware(handler)
	handler = handlers.LoggingMiddleware(handler)
	handler = handlers.RecoveryMiddleware(handler)
	handler = handlers.CORSMiddleware(handler)

	server := &http.Server{
		Addr:    cfg.ListenAddr(),
		Handler: handler,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		fx.Fprintln(os.Stderr, "{info}nous serving on{reset} {}", cfg.ListenAddr())
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fx.Flogln(os.Stderr, "server error: {}", err)
			os.Exit(1)
		}
	}()

	<-quit
	fx.Fprintln(os.Stderr, "{warning}shutting down...{reset}")
	server.Close()
	return nil
}
