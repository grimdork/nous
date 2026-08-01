package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/grimdork/nous/internal/comments"
)

type commentRequest struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Content  string `json:"content"`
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
	if h.comments == nil {
		serverError(w, fmt.Errorf("comment service unavailable"))
		return
	}
	page, err := h.db.GetPublishedPageByPath(h.resolveSiteID(r), path)
	if err != nil || !page.CommentsEnabled {
		notFound(w, "Comments")
		return
	}

	posts, err := h.comments.FetchPosts(r.Context(), comments.CommentPath(path))
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, posts)
}

func (h *Handler) serveCommentsPOST(w http.ResponseWriter, r *http.Request) {
	if h.comments == nil {
		serverError(w, fmt.Errorf("comment service unavailable"))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	var req commentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
		return
	}

	req.Path = strings.TrimSpace(req.Path)
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	if req.Path == "" || req.Content == "" || req.Email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Missing required fields"})
		return
	}
	if len(req.Path) > 255 || len(req.Name) > 255 || len(req.Email) > 320 || len(req.Content) > 100000 {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "Comment is too large"})
		return
	}
	page, err := h.db.GetPublishedPageByPath(h.resolveSiteID(r), req.Path)
	if err != nil || !page.CommentsEnabled {
		notFound(w, "Comments")
		return
	}

	// Identity mapping
	userID, err := h.comments.GetUserID(r.Context(), req.Name, req.Email, clientIP(r))
	if err != nil {
		serverError(w, err)
		return
	}

	// Guests get read/write access to the comment namespace.
	perms := "comments:rw"

	var post any
	commentPath := comments.CommentPath(req.Path)
	if req.ParentID == "" {
		post, err = h.comments.CreateThread(r.Context(), commentPath, userID, req.Name, req.Content, perms)
	} else {
		belongs, parentErr := h.comments.ParentInPath(r.Context(), req.ParentID, commentPath)
		if parentErr != nil || !belongs {
			notFound(w, "Parent comment")
			return
		}
		post, err = h.comments.CreatePost(r.Context(), req.ParentID, userID, req.Name, req.Content, perms)
	}

	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, post)
}
