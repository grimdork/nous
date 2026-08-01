package handlers

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/comments"
	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
	"github.com/grimdork/nous/internal/plugin"
	"github.com/grimdork/nous/internal/publisher"
	"github.com/grimdork/nous/internal/session"
	"github.com/grimdork/nous/internal/template"
)

type contextKey string

const userContextKey contextKey = "user"

type Handler struct {
	cfg       *config.Config
	db        *database.DB
	sessions  *session.Store
	auth      *authHandler
	tmpl      *template.Engine
	publisher *publisher.Publisher
	plugins   *plugin.Engine
	comments  *comments.Service
}

func New(cfg *config.Config, db *database.DB, sessions *session.Store, tmpl *template.Engine, pub *publisher.Publisher, comms ...*comments.Service) *Handler {
	h := &Handler{
		cfg:       cfg,
		db:        db,
		sessions:  sessions,
		tmpl:      tmpl,
		publisher: pub,
	}
	if len(comms) > 0 {
		h.comments = comms[0]
	}
	h.auth = &authHandler{Handler: h}
	return h
}

func (h *Handler) SetPluginEngine(pe *plugin.Engine) {
	h.plugins = pe
}

func (h *Handler) PluginEngine() *plugin.Engine {
	return h.plugins
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rawPath := r.URL.Path

	if strings.HasPrefix(rawPath, h.cfg.AdminPath) {
		h.serveAdmin(w, r)
		return
	}

	if rawPath == "/health" {
		w.Header().Set("Content-Type", "application/json")
		if err := h.db.Ping(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"status": "error", "error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		return
	}

	if strings.HasPrefix(rawPath, "/api/comments") {
		h.serveComments(w, r)
		return
	}

	h.servePublic(w, r)
}

func (h *Handler) serveAdmin(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	if strings.HasPrefix(path, h.cfg.AdminPath+"api/") {
		user := h.authenticateRequest(r)
		if user == nil {
			if strings.HasPrefix(path, h.cfg.AdminPath+"api/auth/login") {
				h.auth.serveAPI(w, r)
				return
			}
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Not authenticated"})
			return
		}
		r = contextWithUser(r, user)
		h.serveAdminAPI(w, r)
		return
	}

	if path == h.cfg.AdminPath+"login" {
		h.serveAdminLogin(w, r)
		return
	}

	if strings.HasPrefix(path, h.cfg.AdminPath+"static/") {
		h.serveAdminStatic(w, r)
		return
	}

	h.serveAdminIndex(w, r)
}

func (h *Handler) serveAdminLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := h.tmpl.Render(w, "admin/login.gohtml", map[string]any{
		"Title":     "Login",
		"AdminPath": h.cfg.AdminPath,
	})
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}

func (h *Handler) serveAdminIndex(w http.ResponseWriter, r *http.Request) {
	user := h.authenticateRequest(r)
	if user == nil {
		http.Redirect(w, r, h.cfg.AdminPath+"login", http.StatusFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := h.tmpl.Render(w, "admin/index.gohtml", map[string]any{
		"Title":     "Dashboard",
		"AdminPath": h.cfg.AdminPath,
		"ShowSites": !h.cfg.SingleSite,
	})
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) serveAdminStatic(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, h.cfg.AdminPath+"static/")
	name = filepath.Clean(name)
	if strings.HasPrefix(name, "..") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	ext := filepath.Ext(name)
	switch ext {
	case ".css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case ".js":
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	default:
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	}

	content, err := h.tmpl.ReadFile("admin/static/" + name)
	if err != nil {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	w.Write([]byte(content))
}

func (h *Handler) authenticateRequest(r *http.Request) *models.User {
	bearer := r.Header.Get("Authorization")
	if strings.HasPrefix(bearer, "Bearer ") {
		key, err := h.db.GetAPIKeyBySecret(bearer[7:])
		if err == nil && key != nil {
			user, uerr := h.db.GetUserByID(key.UserID)
			if uerr == nil {
				return user
			}
		}
		return nil
	}

	token := h.sessions.GetCookie(r)
	if token == "" {
		return nil
	}

	sess, err := h.sessions.Get(token)
	if err != nil || sess == nil {
		return nil
	}

	if sess.IP != "" && sess.IP != clientIP(r) {
		return nil
	}

	user, err := h.db.GetUserByID(sess.UserID)
	if err != nil {
		return nil
	}

	return user
}

func getUserFromContext(r *http.Request) *models.User {
	user, ok := r.Context().Value(userContextKey).(*models.User)
	if !ok {
		return nil
	}
	return user
}

func contextWithUser(r *http.Request, user *models.User) *http.Request {
	ctx := context.WithValue(r.Context(), userContextKey, user)
	return r.WithContext(ctx)
}

func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		if i := strings.IndexByte(fwd, ','); i > 0 {
			return strings.TrimSpace(fwd[:i])
		}
		return strings.TrimSpace(fwd)
	}
	if rip := r.Header.Get("X-Real-IP"); rip != "" {
		return rip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		fx.Flogln(os.Stderr, "writeJSON error: {}", err)
	}
}
