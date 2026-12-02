package publisher

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/models"
)

type CalendarMonth struct {
	Month string
	Posts []models.Page
}

type CalendarYear struct {
	Year   string
	Months []CalendarMonth
}

func groupPostsByMonth(posts []models.Page) []CalendarYear {
	groups := make(map[string]map[string][]models.Page)
	for _, p := range posts {
		if p.PublishedAt == nil || p.PublishedAt.IsZero() {
			continue
		}
		y := p.PublishedAt.Format("2006")
		m := p.PublishedAt.Format("January")
		if groups[y] == nil {
			groups[y] = make(map[string][]models.Page)
		}
		groups[y][m] = append(groups[y][m], p)
	}
	var years []CalendarYear
	for y := range groups {
		cy := CalendarYear{Year: y}
		for m := range groups[y] {
			cy.Months = append(cy.Months, CalendarMonth{Month: m, Posts: groups[y][m]})
		}
		years = append(years, cy)
	}
	return years
}

func (p *Publisher) publishBlogFront(siteID int64, allPages []models.Page) error {
	outDir := filepath.Join(p.dir, "sites", fmt.Sprint(siteID), "public")

	homePage, err := p.db.GetHomePage(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading home page for site {}: {}", siteID, err)
	}
	if homePage != nil {
		outDir = filepath.Join(outDir, "blog")
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("creating blog output directory: %w", err)
	}

	var posts []models.Page
	var blogPage *models.Page
	for i := range allPages {
		if allPages[i].Type == "post" && allPages[i].Status == "published" {
			posts = append(posts, allPages[i])
		}
		if blogPage == nil && allPages[i].Status == "published" && (allPages[i].Type == "blog" || allPages[i].SidebarMode == "blog") {
			blogPage = &allPages[i]
		}
	}

	// If no blog page exists, don't generate a blog front
	if blogPage == nil {
		return nil
	}

	site, err := p.db.GetSite(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading site {} for blog front: {}", siteID, err)
	}
	settings, err := p.db.GetAllSettings(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading settings for site {} blog front: {}", siteID, err)
	}
	navData := p.loadNavbars(siteID, "blog")
	sidebarData, err := p.db.ListSidebars(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading sidebars for site {} blog front: {}", siteID, err)
	}

	var currentURL string
	if homePage != nil {
		currentURL = "/blog/"
	} else {
		currentURL = "/"
	}

	sidebarPos := "right"
	blogStyle := "index"
	postsPerPage := 5
	if blogPage != nil {
		if blogPage.SidebarPos != "" {
			sidebarPos = blogPage.SidebarPos
		}
		if blogPage.BlogStyle != "" {
			blogStyle = blogPage.BlogStyle
		}
		if blogPage.PostsPerPage > 0 {
			postsPerPage = blogPage.PostsPerPage
		}
	}

	if len(posts) > postsPerPage {
		posts = posts[:postsPerPage]
	}

	data := map[string]any{
		"Posts":           posts,
		"PageType":        "blog",
		"SidebarMode":     "blog",
		"Site":            site,
		"CommentsEnabled": blogPage.CommentsEnabled,
		"Settings":        settings,
		"NavbarWithItems": navData,
		"Sidebars":        sidebarData,
		"Title":           "Home",
		"CurrentURL":      currentURL,
		"SidebarPos":      sidebarPos,
		"BlogStyle":       blogStyle,
	}

	if blogStyle == "calendar" {
		data["CalendarData"] = groupPostsByMonth(posts)
	}

	blogWidgets := p.loadBlogWidgets(siteID)
	for k, v := range blogWidgets {
		data[k] = v
	}

	catNav := p.loadCategoryNav(siteID)
	for k, v := range catNav {
		data[k] = v
	}

	footerHTML2, footerFilter2 := p.loadFooter(siteID)
	data["SiteFooter"] = footerHTML2
	data["ShowFooter"] = footerHTML2 != "" && matchPageTypeFilter(footerFilter2, "blog")

	outPath := filepath.Join(outDir, "index.html")
	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("creating blog output file: %w", err)
	}
	defer f.Close()

	return p.renderComposed(f, siteID, "$blog_front", data)
}

func (p *Publisher) loadBlogWidgets(siteID int64) map[string]any {
	out := make(map[string]any)
	settings, err := p.db.GetAllSettings(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading settings for site {} blog widgets: {}", siteID, err)
	}

	showRecent := true
	recentCount := 5
	showCategories := true
	showArchive := true

	for k, v := range settings {
		switch k {
		case "blog_show_recent":
			showRecent = v != "false"
		case "blog_recent_count":
			fmt.Sscanf(v, "%d", &recentCount)
		case "blog_show_categories":
			showCategories = v != "false"
		case "blog_show_archive":
			showArchive = v != "false"
		}
	}

	if showRecent {
		recent, err := p.db.ListRecentPosts(siteID, recentCount)
		if err != nil {
			fx.Flogln(os.Stderr, "Error loading recent posts for site {}: {}", siteID, err)
		} else {
			out["RecentPosts"] = recent
		}
	}

	if showCategories {
		cats, err := p.db.ListCategories(siteID)
		if err != nil {
			fx.Flogln(os.Stderr, "Error loading categories for site {}: {}", siteID, err)
		} else {
			out["AllCategories"] = cats
		}
	}

	if showArchive {
		archive, err := p.db.GetArchiveMonths(siteID)
		if err != nil {
			fx.Flogln(os.Stderr, "Error loading archive months for site {}: {}", siteID, err)
		} else {
			out["Archive"] = archive
		}
	}

	tags := p.loadUsedTags(siteID)
	if len(tags) > 0 {
		out["UsedTags"] = tags
	}

	return out
}

func (p *Publisher) loadUsedTags(siteID int64) []models.Tag {
	tags, err := p.db.ListUsedTags(siteID)
	if err != nil {
		return nil
	}
	return tags
}
