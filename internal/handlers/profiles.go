package handlers

import (
	"net/http"
	"strconv"

	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handleProfiles(w http.ResponseWriter, r *http.Request, idStr string, user *models.User) {
	siteID := h.getSiteID(r)

	if idStr == "members" {
		h.handleProfileMembers(w, r, user)
		return
	}

	switch r.Method {
	case "GET":
		if idStr != "" {
			id, err := strconv.ParseInt(idStr, 10, 64)
			if err != nil {
				badRequest(w, "Invalid profile ID")
				return
			}
			profile, err := h.db.GetProfileForSite(siteID, id)
			if err != nil {
				notFound(w, "Profile")
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"profile": profile})
			return
		}
		var profiles []models.AttributionProfile
		var err error
		if user.IsEditor() {
			profiles, err = h.db.ListProfiles(siteID)
		} else {
			profiles, err = h.db.ListUserProfiles(siteID, user.ID)
		}
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"profiles": profiles})

	case "POST":
		if !requireEditor(w, user) {
			return
		}
		var body struct {
			Name string `json:"name"`
			Type string `json:"type"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.Name == "" {
			badRequest(w, "Name is required")
			return
		}
		profileType := body.Type
		if profileType == "" {
			profileType = "group"
		}
		profile, err := h.db.CreateProfile(siteID, body.Name, "", profileType)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"profile": profile})

	case "PUT":
		if !requireEditor(w, user) {
			return
		}
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		var body struct {
			Name string `json:"name"`
			Slug string `json:"slug"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if body.Name == "" {
			badRequest(w, "Name is required")
			return
		}
		if err := h.db.UpdateProfileForSite(siteID, id, body.Name, body.Slug); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	case "DELETE":
		if !requireEditor(w, user) {
			return
		}
		id, ok := parseID(w, idStr)
		if !ok {
			return
		}
		if err := h.db.DeleteProfileForSite(siteID, id); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) handleProfileMembers(w http.ResponseWriter, r *http.Request, user *models.User) {
	siteID := h.getSiteID(r)
	profileIDStr := r.URL.Query().Get("profile_id")
	profileID, err := strconv.ParseInt(profileIDStr, 10, 64)
	if err != nil {
		badRequest(w, "profile_id query parameter required")
		return
	}
	if _, err := h.db.GetProfileForSite(siteID, profileID); err != nil {
		notFound(w, "Profile")
		return
	}

	switch r.Method {
	case "GET":
		members, err := h.db.GetProfileMembers(profileID)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"members": members})

	case "PUT":
		if !requireEditor(w, user) {
			return
		}
		var body struct {
			UserIDs []int64 `json:"user_ids"`
		}
		if !decodeJSON(w, r, &body) {
			return
		}
		if err := h.db.SetProfileMembers(profileID, body.UserIDs); err != nil {
			serverError(w, err)
			return
		}
		writeOK(w)

	default:
		methodNotAllowed(w)
	}
}
