package session

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

type Store struct {
	db         *database.DB
	ttl        time.Duration
	renewAfter time.Duration
	stopCh     chan struct{}
	secure     bool
}

func New(db *database.DB, ttlMinutes int, secure bool) *Store {
	ttl := time.Duration(ttlMinutes) * time.Minute
	renewAfter := ttl / 2

	s := &Store{
		db:         db,
		ttl:        ttl,
		renewAfter: renewAfter,
		stopCh:     make(chan struct{}),
		secure:     secure,
	}
	go s.cleanupLoop()
	return s
}

func (s *Store) Stop() {
	close(s.stopCh)
}

func (s *Store) Create(userID int64, ip string) (*models.Session, error) {
	token, err := generateToken()
	if err != nil {
		return nil, fmt.Errorf("session: generating token: %w", err)
	}

	expiresAt := models.NewTimestamp(time.Now().UTC().Add(s.ttl))

	_, err = s.db.ExecQ(
		`INSERT INTO sessions (token, user_id, expires_at, ip)
		 VALUES (?, ?, ?, ?)`,
		token, userID, expiresAt, ip,
	)
	if err != nil {
		return nil, fmt.Errorf("session: inserting: %w", err)
	}

	return &models.Session{
		Token:     token,
		UserID:    userID,
		ExpiresAt: expiresAt,
		IP:        ip,
	}, nil
}

func (s *Store) Get(token string) (*models.Session, error) {
	sess := &models.Session{}
	err := s.db.QueryRowQ(
		`SELECT token, user_id, expires_at, ip
		 FROM sessions WHERE token = ?`, token,
	).Scan(&sess.Token, &sess.UserID, &sess.ExpiresAt, &sess.IP)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("session: getting: %w", err)
	}

	if sess.ExpiresAt.Before(time.Now().UTC()) {
		if err := s.Delete(token); err != nil {
			fx.Flogln(os.Stderr, "session: deleting expired: {}", err)
		}
		return nil, nil
	}

	if sess.ExpiresAt.Before(time.Now().UTC().Add(s.renewAfter)) {
		newExpiry := models.NewTimestamp(time.Now().UTC().Add(s.ttl))
		if _, err := s.db.ExecQ(
			`UPDATE sessions SET expires_at = ? WHERE token = ?`,
			newExpiry, token,
		); err != nil {
			fx.Flogln(os.Stderr, "session: renewing: {}", err)
		}
		sess.ExpiresAt = newExpiry
	}

	return sess, nil
}

func (s *Store) Delete(token string) error {
	_, err := s.db.ExecQ("DELETE FROM sessions WHERE token = ?", token)
	if err != nil {
		return fmt.Errorf("session: deleting: %w", err)
	}
	return nil
}

func (s *Store) DeleteByUser(userID int64) error {
	_, err := s.db.ExecQ("DELETE FROM sessions WHERE user_id = ?", userID)
	if err != nil {
		return fmt.Errorf("session: deleting by user: %w", err)
	}
	return nil
}

func (s *Store) SetCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "nous_session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(s.ttl.Seconds()),
	})
}

func (s *Store) ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "nous_session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (s *Store) GetCookie(r *http.Request) string {
	c, err := r.Cookie("nous_session")
	if err != nil {
		return ""
	}
	return c.Value
}

func (s *Store) cleanupLoop() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.cleanupExpired()
		case <-s.stopCh:
			return
		}
	}
}

func (s *Store) cleanupExpired() {
	if _, err := s.db.ExecQ(
		"DELETE FROM sessions WHERE expires_at < ?",
		models.NewTimestamp(time.Now().UTC()),
	); err != nil {
		fx.Flogln(os.Stderr, "session: cleanupExpired: {}", err)
	}
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
