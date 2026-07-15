package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/grimdork/nous/internal/comments"
)

type commentRequest struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Content string `json:"content"`
	ParentID string `json:"parent_id"`
}

func (h *Handler) serveComments(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.serveCommentsGET(w, r)
	case http.MethodPost:
		h.serveCommentsPOST(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
	}
}

func (h *Handler) serveCommentsGET(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing path parameter"})
		return
	}

	// Map nous path to karu path
	karuPath := "comments" + path
	
	// We need to fetch the thread from karu. 
	// Since we don't have a a high-level 'GetThread' in the provided karu.go snippet (it was just README),
	// I will assume karu provides a way to fetch posts by path.
	// Looking at the README, it mentions "Hierarchical paths".
	// I'll use a speculative call to h.comments.Karu.GetPosts(ctx, path, permissions)
	// Wait, the karu instance is private in Service. I should add a method to Service.
	
	posts, err := h.comments.FetchPosts(r.Context(), karuPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, posts)
}

func (h *Handler) serveCommentsPOST(w http.ResponseWriter, r *http.Request) {
	var req commentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	if req.Path == "" || req.Content == "" || req.Email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing required fields"})
		return
	}

	// Identity mapping
	userID, err := h.comments.GetUserID(r.Context(), req.Name, req.Email, clientIP(r))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Identity mapping failed"})
		return
	}

	karuPath := "comments" + req.Path
	
	// Permissions: guests get 'rw'
	perms := "comments:rw"

	var post any
	if req.ParentID == "" {
		post, err = h.comments.CreateThread(r.Context(), karuPath, userID, req.Name, req.Content, perms)
	} else {
		post, err = h.comments.CreatePost(r.Context(), req.ParentID, userID, req.Name, req.Content, perms)
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to post comment"})
		return
	}

	writeJSON(w, http.StatusOK, post)
}
