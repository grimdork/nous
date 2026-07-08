package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/grimdork/nous/internal/config"
	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/plugin"
	"github.com/grimdork/nous/internal/publisher"
	"github.com/grimdork/nous/internal/session"
	"github.com/grimdork/nous/internal/template"
	"github.com/grimdork/nous/templates"
	"golang.org/x/crypto/bcrypt"
)

type testFixture struct {
	db        *database.DB
	handler   *Handler
	sessions  *session.Store
	mux       http.Handler
	cfg       *config.Config
	userID    int64
	siteID    int64
	csrfToken string
}

func newTestFixture(t *testing.T) *testFixture {
	t.Helper()

	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatalf("opening test db: %s", err)
	}
	t.Cleanup(func() { db.Close() })

	if err := db.RunMigrations(); err != nil {
		t.Fatalf("running migrations: %s", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("adminpass"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("generating hash: %s", err)
	}
	user, err := db.CreateUser("admin@test.com", string(hash), "Admin", "administrator")
	if err != nil {
		t.Fatalf("creating user: %s", err)
	}

	site, err := db.CreateSite("Test Site", "test.example.com", user.ID)
	if err != nil {
		t.Fatalf("creating site: %s", err)
	}

	cfg := &config.Config{
		Host:          "127.0.0.1",
		Port:          8099,
		DSN:           ":memory:",
		DataDir:       t.TempDir(),
		AdminPath:     "/_admin/",
		SessionTTL:    1440,
		SecureCookies: false,
	}

	sessions := session.New(db, cfg.SessionTTL, cfg.SecureCookies)
	t.Cleanup(sessions.Stop)

	tmpl := template.New(templates.Core, "")
	pub := publisher.New(db, tmpl, cfg.DataDir)
	h := New(cfg, db, sessions, tmpl, pub)

	pe, err := plugin.NewEngine(cfg, db)
	if err != nil {
		t.Fatalf("creating plugin engine: %s", err)
	}
	h.SetPluginEngine(pe)
	pub.SetPluginEngine(pe)

	csrfToken, err := generateCSRFToken()
	if err != nil {
		t.Fatalf("generating csrf token: %s", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", h)

	var handler http.Handler = mux
	handler = CSRFMiddleware(handler)
	handler = EnsureCSRFToken(false)(handler)
	handler = SecurityHeadersMiddleware(handler)
	handler = CORSMiddleware(handler)

	return &testFixture{
		db:        db,
		handler:   h,
		sessions:  sessions,
		mux:       handler,
		cfg:       cfg,
		userID:    user.ID,
		siteID:    site.ID,
		csrfToken: csrfToken,
	}
}

func (f *testFixture) login(t *testing.T) string {
	t.Helper()
	sess, err := f.sessions.Create(f.userID, "127.0.0.1")
	if err != nil {
		t.Fatalf("creating session: %s", err)
	}
	return sess.Token
}

func (f *testFixture) request(t *testing.T, method, path, body string, sessionToken string) *httptest.ResponseRecorder {
	t.Helper()
	var reqBody *bytes.Reader
	if body != "" {
		reqBody = bytes.NewReader([]byte(body))
	} else {
		reqBody = bytes.NewReader(nil)
	}
	r := httptest.NewRequest(method, path, reqBody)
	r.Host = "test.example.com"
	r.RemoteAddr = "127.0.0.1:12345"
	r.AddCookie(&http.Cookie{Name: "csrf_token", Value: f.csrfToken})
	if sessionToken != "" {
		r.AddCookie(&http.Cookie{Name: "nous_session", Value: sessionToken})
	}
	r.Header.Set("Content-Type", "application/json")
	if method != "GET" && method != "HEAD" && method != "OPTIONS" {
		r.Header.Set("X-CSRF-Token", f.csrfToken)
	}
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)
	return w
}

func itos(n int64) string {
	return strconv.FormatInt(n, 10)
}

func TestHealthEndpoint(t *testing.T) {
	f := newTestFixture(t)
	w := f.request(t, "GET", "/health", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}
