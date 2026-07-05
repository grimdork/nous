package session

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grimdork/nous/internal/database"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatalf("opening test db: %s", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.RunMigrations(); err != nil {
		t.Fatalf("running migrations: %s", err)
	}
	s := New(db, 1440, false)
	t.Cleanup(s.Stop)
	return s
}

func TestCreateAndGetSession(t *testing.T) {
	s := newTestStore(t)

	sess, err := s.Create(1, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if sess.Token == "" {
		t.Fatal("token is empty")
	}
	if sess.UserID != 1 {
		t.Fatalf("expected user 1, got %d", sess.UserID)
	}

	got, err := s.Get(sess.Token)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("session is nil")
	}
	if got.UserID != 1 {
		t.Fatalf("expected user 1, got %d", got.UserID)
	}
}

func TestGetExpiredSession(t *testing.T) {
	s := newTestStore(t)

	// Create a session with very short TTL
	shortStore := New(s.db, 0, false)
	t.Cleanup(shortStore.Stop)

	sess, _ := shortStore.Create(1, "127.0.0.1")

	// Should return nil for expired session
	got, err := shortStore.Get(sess.Token)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatal("expected nil for expired session")
	}
}

func TestGetNonexistentSession(t *testing.T) {
	s := newTestStore(t)

	got, err := s.Get("nonexistent-token")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatal("expected nil for nonexistent token")
	}
}

func TestDeleteSession(t *testing.T) {
	s := newTestStore(t)

	sess, _ := s.Create(1, "127.0.0.1")
	if err := s.Delete(sess.Token); err != nil {
		t.Fatal(err)
	}

	got, _ := s.Get(sess.Token)
	if got != nil {
		t.Fatal("expected nil after delete")
	}
}

func TestDeleteByUser(t *testing.T) {
	s := newTestStore(t)

	s.Create(1, "127.0.0.1")
	s.Create(1, "127.0.0.1")

	if err := s.DeleteByUser(1); err != nil {
		t.Fatal(err)
	}
}

func TestSetCookie(t *testing.T) {
	s := newTestStore(t)
	w := httptest.NewRecorder()

	s.SetCookie(w, "test-token")
	resp := w.Result()
	cookies := resp.Cookies()

	var found bool
	for _, c := range cookies {
		if c.Name == "nous_session" && c.Value == "test-token" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("session cookie not found in response")
	}
}

func TestClearCookie(t *testing.T) {
	s := newTestStore(t)
	w := httptest.NewRecorder()

	s.ClearCookie(w)
	resp := w.Result()

	for _, c := range resp.Cookies() {
		if c.Name == "nous_session" && c.MaxAge == -1 {
			return
		}
	}
	t.Fatal("expected maxAge=-1 to clear cookie")
}

func TestGetCookie(t *testing.T) {
	s := newTestStore(t)

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: "nous_session", Value: "tok"})

	token := s.GetCookie(r)
	if token != "tok" {
		t.Fatalf("expected tok, got %s", token)
	}
}

func TestCleanupExpiredSessions(t *testing.T) {
	s := newTestStore(t)

	// Create a session with negative TTL (already expired)
	shortStore := New(s.db, -1, false)
	t.Cleanup(shortStore.Stop)

	sess, _ := shortStore.Create(1, "127.0.0.1")

	// Verify session exists in DB
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM sessions WHERE token = ?", sess.Token).Scan(&count)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected 1 session, got %d", count)
	}

	// Clean up expired sessions
	shortStore.cleanupExpired()

	// Verify session was deleted
	err = s.db.QueryRow("SELECT COUNT(*) FROM sessions WHERE token = ?", sess.Token).Scan(&count)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected 0 sessions after cleanup, got %d", count)
	}
}

func TestGetCookieEmpty(t *testing.T) {
	s := newTestStore(t)
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	token := s.GetCookie(r)
	if token != "" {
		t.Fatalf("expected empty, got %s", token)
	}
}
