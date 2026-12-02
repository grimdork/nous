package publisher

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/grimdork/climate/fx"
	"github.com/grimdork/nous/internal/models"
)

func (p *Publisher) publishCategoryPages(siteID int64) error {
	outDir := filepath.Join(p.dir, "sites", fmt.Sprint(siteID), "public")
	catDir := filepath.Join(outDir, "category")
	if err := os.MkdirAll(catDir, 0755); err != nil {
		return fmt.Errorf("creating category output directory: %w", err)
	}

	cats, err := p.db.ListCategories(siteID)
	if err != nil {
		return fmt.Errorf("listing categories: %w", err)
	}

	settings, err := p.db.GetAllSettings(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading settings for site {} category pages: {}", siteID, err)
	}
	catCols := "2"
	for k, v := range settings {
		if k == "category_columns" && (v == "2" || v == "3") {
			catCols = v
		}
	}

	site, err := p.db.GetSite(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading site {} for category pages: {}", siteID, err)
	}
	navData := p.loadNavbars(siteID, "category")
	sidebarData, err := p.db.ListSidebars(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading sidebars for site {} category pages: {}", siteID, err)
	}

	catNav := p.loadCategoryNav(siteID)

	slugs := make([]string, len(cats))
	for i, c := range cats {
		slugs[i] = c.Slug
	}
	contentBySlug, err := p.db.ListContentByCategories(siteID, slugs)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading content by categories for site {}: {}", siteID, err)
	}

	for _, c := range cats {
		content := contentBySlug[c.Slug]
		catOutDir := filepath.Join(catDir, c.Slug)

		data := map[string]any{
			"Category":        c,
			"PageType":        "category",
			"SidebarMode":     "categories",
			"Content":         content,
			"Site":            site,
			"Settings":        settings,
			"NavbarWithItems": navData,
			"Sidebars":        sidebarData,
			"Title":           c.Name,
			"CurrentURL":      "/category/" + c.Slug + "/",
			"CategoryColumns": catCols,
			"AllCategories":   cats,
			"SidebarPos":      "right",
			"CommentsEnabled": false,
		}
		if err := os.MkdirAll(catOutDir, 0755); err != nil {
			return fmt.Errorf("creating category page directory: %w", err)
		}
		for k, v := range catNav {
			data[k] = v
		}

		footerHTML3, footerFilter3 := p.loadFooter(siteID)
		data["SiteFooter"] = footerHTML3
		data["ShowFooter"] = footerHTML3 != "" && matchPageTypeFilter(footerFilter3, "category")

		outPath := filepath.Join(catOutDir, "index.html")
		f, err := os.Create(outPath)
		if err != nil {
			return fmt.Errorf("creating category page file: %w", err)
		}

		if err := p.renderComposed(f, siteID, "category", data); err != nil {
			f.Close()
			return fmt.Errorf("rendering category template: %w", err)
		}
		f.Close()
	}

	return nil
}

func (p *Publisher) loadCategoryNav(siteID int64) map[string]any {
	out := make(map[string]any)
	settings, err := p.db.GetAllSettings(siteID)
	if err != nil {
		fx.Flogln(os.Stderr, "Error loading settings for site {} category nav: {}", siteID, err)
	}

	showNav := true
	catCols := "2"
	for k, v := range settings {
		switch k {
		case "show_category_nav":
			showNav = v != "false"
		case "category_columns":
			if v == "2" || v == "3" {
				catCols = v
			}
		}
	}

	out["ShowCategoryNav"] = showNav
	out["CategoryColumns"] = catCols

	if showNav {
		cats, err := p.db.ListCategories(siteID)
		if err != nil {
			fx.Flogln(os.Stderr, "Error loading categories for site {} category nav: {}", siteID, err)
		} else {
			out["CategoryNavItems"] = cats
		}
	} else {
		out["CategoryNavItems"] = []models.Category{}
	}

	return out
}
