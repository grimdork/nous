package handlers

import (
	"maps"
	"net/http"
	"os"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/models"
)

func (h *Handler) handlePublish(w http.ResponseWriter, r *http.Request, user *models.User) {
	if !requireEditor(w, user) {
		return
	}
	if r.Method != "POST" {
		methodNotAllowed(w)
		return
	}

	if h.publisher == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Publisher not configured"})
		return
	}

	siteID := h.getSiteID(r)

	if h.plugins != nil {
		pages, err := h.db.ListPages(siteID, "", "draft", 0, 0)
		if err == nil {
			for _, pg := range pages {
				filtered, err := h.runPrePublishFilters(pg.Content, user, map[string]interface{}{"site_id": siteID, "page_id": pg.ID})
				if err != nil {
					fx.Flogln(os.Stderr, "Publish filter error on page {}: {}", pg.ID, err)
				} else if filtered != pg.Content {
					pg.Content = filtered
					if err := h.db.UpdatePage(&pg); err != nil {
						fx.Flogln(os.Stderr, "Publish update error on page {}: {}", pg.ID, err)
					}
				}
				pageData := map[string]interface{}{
					"id": pg.ID, "title": pg.Title, "slug": pg.Slug,
					"type": pg.Type, "content": pg.Content,
				}
				allow, msg, err := h.runPrePublishTriggers(pageData, user)
				if err != nil {
					fx.Flogln(os.Stderr, "Publish trigger error on page {}: {}", pg.ID, err)
				}
				if !allow {
					fx.Flogln(os.Stderr, "Publish blocked for page {}: {}", pg.ID, msg)
				}
			}
		}
	}

	if err := h.publisher.PublishSite(siteID); err != nil {
		fx.Flogln(os.Stderr, "Publish error: {}", err)
		serverError(w, err)
		return
	}

	if h.plugins != nil {
		pages, err := h.db.ListPages(siteID, "", "published", 0, 0)
		if err == nil {
			for _, pg := range pages {
				pageData := map[string]interface{}{
					"id": pg.ID, "title": pg.Title, "slug": pg.Slug,
					"type": pg.Type, "content": pg.Content,
				}
				h.runPostPublishTriggers(pageData, user)
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "published"})
}

func (h *Handler) runPrePublishFilters(content string, user *models.User, pageInfo ...map[string]interface{}) (string, error) {
	if h.plugins == nil {
		return content, nil
	}
	var extra map[string]interface{}
	if len(pageInfo) > 0 {
		extra = pageInfo[0]
	}
	out := content
	for _, p := range h.plugins.List() {
		for _, f := range p.Meta.Capabilities.Filters {
			if f.Stage == "pre_publish" {
				var err error
				out, err = h.plugins.RunFilter(p.Meta.ID, f.Name, out, user.Role, extra)
				if err != nil {
					return content, err
				}
			}
		}
	}
	return out, nil
}

func (h *Handler) runPrePublishTriggers(pageData map[string]interface{}, user *models.User) (bool, string, error) {
	if h.plugins == nil {
		return true, "", nil
	}
	for _, p := range h.plugins.List() {
		for _, t := range p.Meta.Capabilities.Triggers {
			if t.Event == "pre_publish" {
				if t.TriggerRole != "" && roleLevel(user.Role) < roleLevel(t.TriggerRole) {
					continue
				}
				allow, errMsg, err := h.plugins.RunTrigger(p.Meta.ID, t.Name, "pre_publish", pageData, user)
				if err != nil {
					return true, "", err
				}
				if !allow {
					return false, errMsg, nil
				}
			}
		}
	}
	return true, "", nil
}

func (h *Handler) runPostPublishTriggers(pageData map[string]interface{}, user *models.User) {
	if h.plugins == nil {
		return
	}
	for _, p := range h.plugins.List() {
		for _, t := range p.Meta.Capabilities.Triggers {
			if t.Event == "post_publish" {
				dataCopy := maps.Clone(pageData)
				go func(pid, tname string, data map[string]interface{}) {
					if _, _, err := h.plugins.RunTrigger(pid, tname, "post_publish", data, user); err != nil {
						fx.Flogln(os.Stderr, "Post-publish trigger error for plugin {}: {}", pid, err)
					}
				}(p.Meta.ID, t.Name, dataCopy)
			}
		}
	}
}

func roleLevel(role string) int {
	switch role {
	case "contributor":
		return 0
	case "author":
		return 1
	case "editor":
		return 2
	case "administrator":
		return 3
	}
	return -1
}
