package handlers

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/models"
)

// ──────────────────────────────────────────────
// Submission rate limiting
// ──────────────────────────────────────────────

type slidingWindowLimit struct {
	mu     sync.Mutex
	traces map[string][]time.Time
	limit  int
	window time.Duration
}

func newSlidingWindowLimit(limit int, window time.Duration) *slidingWindowLimit {
	return &slidingWindowLimit{
		traces: make(map[string][]time.Time),
		limit:  limit,
		window: window,
	}
}

func (s *slidingWindowLimit) allow(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-s.window)

	traces := s.traces[key]
	var kept []time.Time
	for _, t := range traces {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}

	if len(s.traces) > 1024 {
		for k, timestamps := range s.traces {
			if len(timestamps) == 0 || !timestamps[len(timestamps)-1].After(cutoff) {
				delete(s.traces, k)
			}
		}
	}

	if len(kept) >= s.limit {
		s.traces[key] = kept
		return false
	}

	s.traces[key] = append(kept, now)
	return true
}

var (
	pluginIPLimit    = newSlidingWindowLimit(10, 60*time.Second)
	pluginEmailLimit = newSlidingWindowLimit(3, 300*time.Second)
)

// ──────────────────────────────────────────────
// Public endpoint: /_plugin/{id}/{path...}
// ──────────────────────────────────────────────

func (h *Handler) handlePluginPublicEndpoint(w http.ResponseWriter, r *http.Request, siteID int64) {
	path := strings.TrimPrefix(r.URL.Path, "/_plugin/")
	parts := strings.SplitN(path, "/", 2)
	if len(parts) < 1 || parts[0] == "" {
		notFound(w, "Plugin")
		return
	}

	pluginID := parts[0]
	handlerPath := ""
	if len(parts) > 1 {
		handlerPath = "/" + parts[1]
	} else {
		handlerPath = "/"
	}

	if h.plugins == nil {
		notFound(w, "Plugin")
		return
	}

	hdl := h.plugins.LookupHandler(pluginID, r.Method, handlerPath)
	if hdl == nil {
		notFound(w, "Handler")
		return
	}

	ip := clientIP(r)
	if !pluginIPLimit.allow(ip) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Too many submissions"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "Request body too large"})
		return
	}
	if bodyBytes == nil {
		bodyBytes = []byte{}
	}
	r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	_ = r.ParseForm()

	email := r.FormValue("email")
	if email != "" && !pluginEmailLimit.allow(email) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Too many submissions from this email address"})
		return
	}

	form := make(map[string]interface{})
	for k, v := range r.Form {
		if len(v) > 0 {
			form[k] = v[0]
		}
	}

	query := make(map[string]interface{})
	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			query[k] = v[0]
		}
	}

	headers := map[string]interface{}{
		"user_agent":   r.UserAgent(),
		"content_type": r.Header.Get("Content-Type"),
		"referer":      r.Referer(),
		"remote_addr":  r.RemoteAddr,
	}

	args := map[string]interface{}{
		"capability": "handler",
		"method":     r.Method,
		"path":       handlerPath,
		"body":       string(bodyBytes),
		"form":       form,
		"query":      query,
		"headers":    headers,
		"site_id":    siteID,
		"sender_ip":  ip,
	}

	result, err := h.plugins.Invoke(pluginID, args)
	if err != nil {
		serverError(w, err)
		return
	}

	m, ok := result.(map[string]interface{})
	if !ok {
		serverError(w, fmt.Errorf("plugin handler returned invalid result"))
		return
	}

	redirect, _ := m["redirect"].(string)
	if redirect != "" {
		http.Redirect(w, r, redirect, http.StatusFound)
		return
	}

	status := http.StatusOK
	if s, ok := m["status"].(int64); ok {
		status = int(s)
	} else if s, ok := m["status"].(float64); ok {
		status = int(s)
	}

	contentType, _ := m["content_type"].(string)
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}

	body, _ := m["body"].(string)
	w.WriteHeader(status)
	w.Write([]byte(body))
}

// ──────────────────────────────────────────────
// Admin API: messages
// ──────────────────────────────────────────────

func (h *Handler) handleMessages(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	if !requireEditor(w, user) {
		return
	}

	siteID := h.getSiteID(r)

	switch r.Method {
	case "GET":
		if idStr != "" {
			id, ok := parseID(w, idStr)
			if !ok {
				return
			}
			msg, err := h.db.GetPluginMessage(siteID, id)
			if err != nil {
				notFound(w, "Message")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"message": msg})
			return
		}

		pluginID := r.URL.Query().Get("plugin_id")
		status := r.URL.Query().Get("status")
		recipientStr := r.URL.Query().Get("recipient_user_id")
		var recipientUserID int64
		if recipientStr != "" {
			var err error
			recipientUserID, err = strconv.ParseInt(recipientStr, 10, 64)
			if err != nil {
				fx.Flogln(os.Stderr, "plugin handler: parsing recipient user id {}: {}", recipientStr, err)
			}
		}
		offset, _ := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
		limit, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)
		if limit <= 0 || limit > 100 {
			limit = 50
		}

		msgs, err := h.db.ListPluginMessages(siteID, pluginID, status, recipientUserID, int(offset), int(limit))
		if err != nil {
			serverError(w, err)
			return
		}
		if msgs == nil {
			msgs = []models.PluginMessage{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"messages": msgs})

	case "PATCH":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		var body struct {
			Status string `json:"status"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.Status == "" {
			badRequest(w, "status required")
			return
		}
		if err := h.db.UpdatePluginMessageStatus(siteID, id, body.Status); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	case "DELETE":
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.DeletePluginMessage(siteID, id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}
