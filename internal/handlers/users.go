package handlers

import (
	"net/http"

	"github.com/grimdork/nous/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func (h *Handler) handleUsers(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if !requireAdmin(w, user) {
		return
	}

	switch r.Method {
	case "GET":
		if idStr != "" {
			id, ok := parseID(w, idStr)
			if !ok {
				return
			}
			u, err := h.db.GetUserByID(id)
			if err != nil {
				notFound(w, "User")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"user": u})
			return
		}
		users, err := h.db.ListUsers()
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"users": users})

	case "POST":
		var body struct {
			Email       string `json:"email"`
			Password    string `json:"password"`
			Role        string `json:"role"`
			DisplayName string `json:"display_name"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.Email == "" || body.Password == "" {
			badRequest(w, "Email and password are required")
			return
		}
		if body.Role == "" {
			body.Role = "contributor"
		}
		if body.DisplayName == "" {
			body.DisplayName = body.Email
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to hash password"})
			return
		}
		created, err := h.db.CreateUser(body.Email, string(hash), body.DisplayName, body.Role)
		if err != nil {
			serverError(w, err)
			return
		}
		siteID := h.getSiteID(r)
		h.ensureUserSetup(siteID, created)
		writeJSON(w, http.StatusCreated, map[string]any{"user": created})

	case "PUT":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		var body struct {
			Email       string `json:"email"`
			DisplayName string `json:"display_name"`
			Role        string `json:"role"`
			Password    string `json:"password,omitempty"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		updated := &models.User{
			ID:          id,
			Email:       body.Email,
			DisplayName: body.DisplayName,
			Role:        body.Role,
		}
		if err := h.db.UpdateUser(updated); err != nil {
			serverError(w, err)
			return
		}
		if body.Password != "" {
			hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to hash password"})
				return
			}
			if err := h.db.UpdateUserPassword(id, string(hash)); err != nil {
				serverError(w, err)
				return
			}
		}
		siteID := h.getSiteID(r)
		h.ensureUserSetup(siteID, updated)
		writeOK(w)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if id == user.ID {
			badRequest(w, "Cannot delete yourself")
			return
		}
		if err := h.db.DeleteUser(id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}
