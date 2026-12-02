package publisher

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/models"
)

type GalleryTemplateData struct {
	models.Gallery
	Categories []models.GalleryCategory
	Media      []models.Media
}

func (p *Publisher) PublishSite(siteID int64) error {
	outDir := filepath.Join(p.dir, "sites", fmt.Sprint(siteID), "public")
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	pages, err := p.db.ListPages(siteID, "", "published", 0, 1000)
	if err != nil {
		return fmt.Errorf("listing pages: %w", err)
	}

	for _, page := range pages {
		if err := p.PublishPage(&page); err != nil {
			return fmt.Errorf("publishing page %d: %w", page.ID, err)
		}
	}

	if err := p.publishCSS(siteID); err != nil {
		return fmt.Errorf("publishing CSS: %w", err)
	}

	if err := p.publishTheme(siteID); err != nil {
		return fmt.Errorf("publishing theme: %w", err)
	}

	if err := p.publishBlogFront(siteID, pages); err != nil {
		return fmt.Errorf("publishing blog front: %w", err)
	}

	if err := p.publishCategoryPages(siteID); err != nil {
		return fmt.Errorf("publishing category pages: %w", err)
	}

	return nil
}

func (p *Publisher) PublishPage(page *models.Page) error {
	siteID := page.SiteID
	outDir := filepath.Join(p.dir, "sites", fmt.Sprint(siteID), "public")
	if page.IsHome {
	} else if page.Path != "" {
		outDir = filepath.Join(outDir, page.Path)
	} else {
		slug := page.Slug
		if slug == "" {
			slug = "index"
		}
		outDir = filepath.Join(outDir, slug)
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("creating page output directory: %w", err)
	}

	var pageTypeKey string
	switch page.Type {
	case "page":
		pageTypeKey = "page"
	case "post":
		pageTypeKey = "post"
	case "gallery":
		pageTypeKey = "gallery"
	case "popup":
		pageTypeKey = "popup"
	default:
		pageTypeKey = "page"
	}

	content := page.Content
	if strings.HasPrefix(page.Type, "plugin:") && p.plugins != nil {
		parts := strings.SplitN(page.Type, ":", 3)
		if len(parts) >= 2 {
			pluginID := parts[1]
			pi := p.plugins.Get(pluginID)
			if pi != nil && pi.Meta.Enabled && pi.Meta.Error == "" && len(pi.Meta.Capabilities.PageTypes) > 0 {
				var metaCfg map[string]interface{}
				if page.Meta != "" {
					json.Unmarshal([]byte(page.Meta), &metaCfg)
				}
				result, err := p.plugins.Invoke(pluginID, map[string]interface{}{
					"capability": "page_types",
					"method":     "render",
					"site_id":    siteID,
					"page_id":    page.ID,
					"content":    page.Content,
					"config":     metaCfg,
				})
				if err == nil {
					if m, ok := result.(map[string]interface{}); ok {
						if c, ok := m["content"].(string); ok {
							content = c
						}
					}
				}
			}
		}
	}

	cats, err := p.db.GetPageCategories(page.ID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading categories for page {}: {}", page.ID, err)
	}
	tags, err := p.db.GetPageTags(page.ID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading tags for page {}: {}", page.ID, err)
	}
	author, err := p.db.GetUserByID(page.AuthorID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading author {} for page {}: {}", page.AuthorID, page.ID, err)
	}
	site, err := p.db.GetSite(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading site {} for page {}: {}", siteID, page.ID, err)
	}
	settings, err := p.db.GetAllSettings(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading settings for site {} (page {}): {}", siteID, page.ID, err)
	}

	var galleryData *GalleryTemplateData
	if page.Type == "gallery" && page.GalleryID != nil {
		g, err := p.db.GetGallery(page.SiteID, *page.GalleryID)
		if err != nil {
			fx.Flogln(os.Stderr, "Error loading gallery {} for page {}: {}", *page.GalleryID, page.ID, err)
		} else {
			galleryData = &GalleryTemplateData{Gallery: *g}
			galleryData.Categories, err = p.db.ListGalleryCategories(g.ID)
			if err != nil {
				fx.Flogln(os.Stderr, "Error loading gallery categories for gallery {}: {}", g.ID, err)
			}
			gmItems, err := p.db.ListGalleryMedia(g.ID, nil)
			if err != nil {
				fx.Flogln(os.Stderr, "Error loading gallery media items for gallery {}: {}", g.ID, err)
			} else {
				var mediaIDs []int64
				for _, gm := range gmItems {
					mediaIDs = append(mediaIDs, gm.MediaID)
				}
				if len(mediaIDs) > 0 {
					mediaList, err := p.db.ListMediaByIDs(mediaIDs)
					if err != nil {
						fx.Flogln(os.Stderr, "Error loading media for gallery {}: {}", g.ID, err)
					} else {
						galleryData.Media = mediaList
					}
				}
			}
			switch page.GalleryType {
			case "masonry":
				pageTypeKey = "gallery_masonry"
			case "slideshow":
				pageTypeKey = "gallery_slideshow"
			default:
				pageTypeKey = "gallery_grid"
			}
		}
	}

	authorName := author.DisplayName
	if authorName == "" && author != nil {
		authorName = author.Email
	}

	if settings != nil {
		if blogAttr, ok := settings["blog_attribution"]; ok && blogAttr == "generic" {
			authorName = ""
		}
	}
	if authorName != "" && page.AttributionProfileID != nil {
		profile, pErr := p.db.GetProfile(*page.AttributionProfileID)
		if pErr == nil && profile.Name != "" {
			authorName = profile.Name
		}
	}

	var navData []NavbarWithItems
	if page.ShowNavbar {
		navData = p.loadNavbars(siteID, page.Type)
	}
	sidebarData, err := p.db.ListSidebars(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading sidebars for site {} (page {}): {}", siteID, page.ID, err)
	}

	var currentURL string
	if page.IsHome {
		currentURL = "/"
	} else if page.Path != "" {
		currentURL = "/" + strings.Trim(page.Path, "/") + "/"
	} else {
		currentURL = "/" + page.Slug + "/"
	}

	data := map[string]any{
		"Page":            page,
		"PageType":        page.Type,
		"Categories":      cats,
		"Tags":            tags,
		"Author":          authorName,
		"Site":            site,
		"Settings":        settings,
		"NavbarWithItems": navData,
		"Sidebars":        sidebarData,
		"Content":         template.HTML(sanitizeHTML(content)),
		"Title":           page.Title,
		"GalleryData":     galleryData,
		"CurrentURL":      currentURL,
		"CommentsEnabled": page.CommentsEnabled,
	}

	catNav := p.loadCategoryNav(siteID)
	for k, v := range catNav {
		data[k] = v
	}

	footerHTML, footerFilter := p.loadFooter(siteID)
	data["SiteFooter"] = footerHTML
	data["ShowFooter"] = footerHTML != "" && matchPageTypeFilter(footerFilter, page.Type)

	atts, err := p.db.ListPageAttachments(page.ID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading attachments for page {}: {}", page.ID, err)
	}
	if len(atts) > 0 {
		type attMedia struct {
			Title        string
			Filename     string
			OriginalName string
		}
		var sidebarAtts []attMedia
		var sb strings.Builder
		sb.WriteString(`<div class="page-attachments"><h3>`)
		sb.WriteString(template.HTMLEscapeString(page.AttachmentsTitle))
		sb.WriteString(`</h3><ul>`)
		for _, a := range atts {
			m, mErr := p.db.GetMedia(a.MediaID)
			if mErr != nil {
				continue
			}
			sidebarAtts = append(sidebarAtts, attMedia{
				Title:        a.Title,
				Filename:     m.Filename,
				OriginalName: m.OriginalName,
			})
			sb.WriteString(`<li><a href="/_media/`)
			sb.WriteString(template.URLQueryEscaper(m.Filename))
			sb.WriteString(`">`)
			if a.Title != "" {
				sb.WriteString(template.HTMLEscapeString(a.Title))
			} else {
				sb.WriteString(template.HTMLEscapeString(m.OriginalName))
			}
			sb.WriteString(`</a></li>`)
		}
		sb.WriteString(`</ul></div>`)
		page.Content = strings.ReplaceAll(page.Content, "[attachments]", sb.String())
		data["Content"] = template.HTML(sanitizeHTML(page.Content))
		data["AttachmentsTitle"] = page.AttachmentsTitle
		data["PageAttachments"] = sidebarAtts
	}

	sidebarMode := page.SidebarModeOrDefault()
	if page.Type == "post" {
		sidebarMode = "blog"
	}
	data["SidebarMode"] = sidebarMode

	if page.Type == "post" || sidebarMode == "blog" {
		blogWidgets := p.loadBlogWidgets(siteID)
		for k, v := range blogWidgets {
			data[k] = v
		}
	}

	if sidebarMode == "categories" {
		cats, err := p.db.ListCategories(siteID)
		if err != nil {
			fx.Flogln(os.Stderr, "Error loading categories for site {} (page {}): {}", siteID, page.ID, err)
		}
		if len(cats) > 0 {
			data["AllCategories"] = cats
		}
	}

	sidebarPos := page.SidebarPos
	if sidebarPos == "" {
		sidebarPos = "right"
	}
	data["SidebarPos"] = sidebarPos

	outPath := filepath.Join(outDir, "index.html")
	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer f.Close()

	return p.renderComposed(f, siteID, pageTypeKey, data)
}

func (p *Publisher) RemovePage(page *models.Page) error {
	siteID := page.SiteID
	outDir := filepath.Join(p.dir, "sites", fmt.Sprint(siteID), "public")
	if page.IsHome {
	} else if page.Path != "" {
		outDir = filepath.Join(outDir, page.Path)
	} else {
		slug := page.Slug
		if slug == "" {
			slug = "index"
		}
		outDir = filepath.Join(outDir, slug)
	}
	outPath := filepath.Join(outDir, "index.html")
	if err := os.Remove(outPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing page output: %w", err)
	}
	os.Remove(outDir)
	return nil
}
