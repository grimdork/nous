package handlers

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/grimdork/nous/internal/models"
)

type siteContextKey string

const siteKey siteContextKey = "site_id"

func (h *Handler) servePublic(w http.ResponseWriter, r *http.Request) {
	siteID := h.resolveSiteID(r)

	if strings.HasPrefix(r.URL.Path, "/_search") {
		h.handleSearch(w, r, siteID)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/_posts") {
		h.handlePosts(w, r, siteID)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/_media/") {
		h.serveSiteMedia(w, r, siteID)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/_plugin/") {
		h.handlePluginPublicEndpoint(w, r, siteID)
		return
	}

	publicDir := filepath.Join(h.cfg.DataDir, "sites", fmt.Sprint(siteID), "public")
	fs := http.FileServer(http.Dir(publicDir))

	path := r.URL.Path
	if path == "/" {
		indexPath := filepath.Join(publicDir, "index.html")
		if _, err := os.Stat(indexPath); err == nil {
			http.ServeFile(w, r, indexPath)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1.0"><title>Welcome</title><style>body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;text-align:center;padding:4rem 1rem;color:#333;background:#f5f5f5;margin:0}h1{font-size:2rem;margin-bottom:1rem}p{font-size:1.125rem;line-height:1.5;margin:0.5rem 0}a{color:#007bff;text-decoration:none}a:hover{text-decoration:underline}</style></head>
<body><h1>Welcome to Nous</h1><p>No pages published yet.</p><p><a href="%s">Admin Panel</a></p></body>
</html>`, h.cfg.AdminPath)
		return
	}

	r.URL.Path = path
	fs.ServeHTTP(w, r)
}

func (h *Handler) serveSiteMedia(w http.ResponseWriter, r *http.Request, siteID int64) {
	domains, _ := h.db.GetSetting(siteID, "hotlink_domains")
	if domains != "" {
		referer := r.Header.Get("Referer")
		if referer != "" {
			u, err := url.Parse(referer)
			if err == nil && u.Host != "" {
				allowed := false
				for _, d := range strings.Split(domains, ",") {
					d = strings.TrimSpace(d)
					if u.Host == d {
						allowed = true
						break
					}
				}
				if !allowed {
					http.Error(w, "Forbidden", http.StatusForbidden)
					return
				}
			}
		}
	}

	name := strings.TrimPrefix(r.URL.Path, "/_media/")
	name = strings.TrimPrefix(name, "media/")
	name = filepath.Clean(name)
	mediaDir := filepath.Join(h.cfg.DataDir, "sites", fmt.Sprint(siteID), "media")
	mediaPath := filepath.Join(mediaDir, name)
	if !strings.HasPrefix(mediaPath, mediaDir+string(filepath.Separator)) && mediaPath != mediaDir {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	http.ServeFile(w, r, mediaPath)
}

func (h *Handler) resolveSiteID(r *http.Request) int64 {
	host := r.Host
	if host != "" {
		site, err := h.db.GetSiteByDomain(strings.Split(host, ":")[0])
		if err == nil && site != nil {
			return site.ID
		}
	}

	sites, err := h.db.ListSites()
	if err != nil || len(sites) == 0 {
		return 1
	}
	return sites[0].ID
}

func (h *Handler) handleSearch(w http.ResponseWriter, r *http.Request, siteID int64) {
	q := strings.ToLower(r.URL.Query().Get("q"))
	if q == "" {
		badRequest(w, "Missing query")
		return
	}

	pages, err := h.db.ListPages(siteID, "", "published", 0, 50)
	if err != nil {
		serverError(w, err)
		return
	}

	var results []models.Page
	for _, p := range pages {
		lowerTitle := strings.ToLower(p.Title)
		lowerContent := strings.ToLower(p.Content)
		if strings.Contains(lowerTitle, q) || strings.Contains(lowerContent, q) {
			results = append(results, p)
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if len(results) == 0 {
		w.Write([]byte(`<p class="search-none">No results found.</p>`))
		return
	}
	w.Write([]byte(`<div class="search-results">`))
	for _, p := range results {
		link := fmt.Sprintf(`<a href="/%s/" class="search-result">`, html.EscapeString(p.Slug))
		w.Write([]byte(fmt.Sprintf(`%s<h4>%s</h4><p>%s</p></a>`, link, html.EscapeString(p.Title), html.EscapeString(truncate(p.Content, 150)))))
	}
	w.Write([]byte(`</div>`))
}

func (h *Handler) handlePosts(w http.ResponseWriter, r *http.Request, siteID int64) {
	offsetStr := r.URL.Query().Get("offset")
	offset, _ := strconv.Atoi(offsetStr)
	limit := 5
	catSlug := r.URL.Query().Get("category")
	tagSlug := r.URL.Query().Get("tag")

	var pages []models.Page
	var err error
	filterParam := ""

	if catSlug != "" {
		pages, err = h.db.ListPostsByCategory(siteID, catSlug, offset, limit)
		filterParam = "&category=" + catSlug
	} else if tagSlug != "" {
		pages, err = h.db.ListPostsByTag(siteID, tagSlug, offset, limit)
		filterParam = "&tag=" + tagSlug
	} else {
		pages, err = h.db.ListPages(siteID, "post", "published", offset, limit)
	}
	if err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<p>Error loading posts.</p>`))
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if len(pages) == 0 && filterParam != "" {
		w.Write([]byte(`<p>No posts found for this filter.</p>`))
		return
	}
	settings, _ := h.db.GetAllSettings(siteID)
	blogAttr := settings["blog_attribution"]
	if blogAttr == "" {
		blogAttr = "personal"
	}

	for _, p := range pages {
		pubDate := ""
		if p.PublishedAt != nil {
			pubDate = p.PublishedAt.Format("Jan 2, 2006")
		}
		if blogAttr == "personal" && p.AttributionProfileID != nil {
			profile, err := h.db.GetProfile(*p.AttributionProfileID)
			if err == nil && profile.Name != "" {
				pubDate += " &mdash; " + profile.Name
			}
		}
		link := fmt.Sprintf("/%s/", p.Slug)
		excerpt := truncate(p.Content, 200)
		w.Write([]byte(fmt.Sprintf(`<article class="post htmx-post">
			<h2><a href="%s">%s</a></h2>
			<div class="post-meta">%s</div>
			<div class="post-excerpt">%s</div>
		</article>`, html.EscapeString(link), html.EscapeString(p.Title), html.EscapeString(pubDate), html.EscapeString(excerpt))))
	}

	if len(pages) == limit {
		nextOffset := offset + limit
		w.Write([]byte(fmt.Sprintf(`<div class="load-more" hx-get="/_posts?offset=%d%s" hx-trigger="click" hx-target="this" hx-swap="outerHTML"><button>Load more</button></div>`, nextOffset, filterParam)))
	}
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
