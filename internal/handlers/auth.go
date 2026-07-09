package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/grimdork/climate/fx"
	"golang.org/x/crypto/bcrypt"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token       string `json:"token,omitempty"`
	UserID      int64  `json:"user_id"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
	CanPublish  bool   `json:"can_publish"`
	IsEditor    bool   `json:"is_editor"`
	Error       string `json:"error,omitempty"`
}

type authHandler struct {
	*Handler
}

func (h *authHandler) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, loginResponse{Error: "Invalid request body"})
		return
	}

	if req.Email == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, loginResponse{Error: "Email and password are required"})
		return
	}

	user, err := h.db.GetUserByEmail(req.Email)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, loginResponse{Error: "Invalid email or password"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		writeJSON(w, http.StatusUnauthorized, loginResponse{Error: "Invalid email or password"})
		return
	}

	sess, err := h.sessions.Create(user.ID, clientIP(r))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, loginResponse{Error: "Failed to create session"})
		return
	}

	h.sessions.SetCookie(w, sess.Token)

	writeJSON(w, http.StatusOK, loginResponse{
		Token:       sess.Token,
		UserID:      user.ID,
		DisplayName: user.DisplayName,
		Role:        user.Role,
		CanPublish:  user.CanPublish(),
		IsEditor:    user.IsEditor(),
	})
}

func (h *authHandler) logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	token := h.sessions.GetCookie(r)
	if token != "" {
		if err := h.sessions.Delete(token); err != nil {
			fx.Flogln(os.Stderr, "auth: logout session delete error: {}", err)
		}
	}
	h.sessions.ClearCookie(w)
	writeOK(w)
}

func (h *authHandler) serveAPI(w http.ResponseWriter, r *http.Request) {
	apiPrefix := strings.TrimRight(h.cfg.AdminPath, "/") + "/api/auth/"
	path := strings.TrimPrefix(r.URL.Path, apiPrefix)
	switch path {
	case "login":
		h.login(w, r)
	case "logout":
		h.logout(w, r)
	case "me":
		h.me(w, r)
	default:
		http.Error(w, "Not found", http.StatusNotFound)
	}
}

func (h *authHandler) me(w http.ResponseWriter, r *http.Request) {
	user := getUserFromContext(r)
	if user == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Not authenticated"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":           user.ID,
		"email":        user.Email,
		"display_name": user.DisplayName,
		"role":         user.Role,
		"can_publish":  user.CanPublish(),
		"is_editor":    user.IsEditor(),
	})
}
