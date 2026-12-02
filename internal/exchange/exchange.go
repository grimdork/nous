package exchange

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

type Export struct {
	Site       models.Site       `json:"site"`
	Settings   map[string]string `json:"settings"`
	Categories []models.Category `json:"categories"`
	Tags       []models.Tag      `json:"tags"`
	Pages      []pageExport      `json:"pages"`
	Navbars    []models.Navbar   `json:"navbars"`
	Sidebars   []models.Sidebar  `json:"sidebars"`
}

type pageExport struct {
	models.Page
	CategoryIDs []int64 `json:"category_ids"`
	TagIDs      []int64 `json:"tag_ids"`
}

func ExportSite(db *database.DB, siteID int64) (*Export, error) {
	site, err := db.GetSite(siteID)
	if err != nil {
		return nil, fmt.Errorf("getting site: %w", err)
	}

	settings, err := db.GetAllSettings(siteID)
	if err != nil {
		return nil, fmt.Errorf("getting settings: %w", err)
	}
	categories, err := db.ListCategories(siteID)
	if err != nil {
		return nil, fmt.Errorf("listing categories: %w", err)
	}
	tags, err := db.ListTags(siteID)
	if err != nil {
		return nil, fmt.Errorf("listing tags: %w", err)
	}
	navbars, err := db.ListNavbars(siteID)
	if err != nil {
		return nil, fmt.Errorf("listing navbars: %w", err)
	}
	sidebars, err := db.ListSidebars(siteID)
	if err != nil {
		return nil, fmt.Errorf("listing sidebars: %w", err)
	}

	pages, err := db.ListPages(siteID, "", "", 0, 10000)
	if err != nil {
		return nil, fmt.Errorf("listing pages: %w", err)
	}

	exp := &Export{
		Site:       *site,
		Settings:   settings,
		Categories: categories,
		Tags:       tags,
		Navbars:    navbars,
		Sidebars:   sidebars,
	}

	pageIDs := make([]int64, len(pages))
	for i, p := range pages {
		pageIDs[i] = p.ID
	}
	catMap, err := db.GetPagesCategories(pageIDs)
	if err != nil {
		return nil, fmt.Errorf("getting page categories: %w", err)
	}
	tagMap, err := db.GetPagesTags(pageIDs)
	if err != nil {
		return nil, fmt.Errorf("getting page tags: %w", err)
	}

	for _, p := range pages {
		pe := pageExport{Page: p}
		pe.CategoryIDs = catMap[p.ID]
		pe.TagIDs = tagMap[p.ID]
		exp.Pages = append(exp.Pages, pe)
	}

	return exp, nil
}

func ExportToFile(db *database.DB, siteID int64, path string) error {
	exp, err := ExportSite(db, siteID)
	if err != nil {
		return err
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating export file: %w", err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(exp)
}

func ImportJSON(db *database.DB, siteID int64, path string, userID int64) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening import file: %w", err)
	}
	defer f.Close()

	var exp Export
	if err := json.NewDecoder(f).Decode(&exp); err != nil {
		return fmt.Errorf("decoding import: %w", err)
	}

	if siteID <= 0 {
		site, err := db.EnsureDefaultSite(exp.Site.Name, userID)
		if err != nil {
			return fmt.Errorf("ensuring site: %w", err)
		}
		siteID = site.ID
	}

	for k, v := range exp.Settings {
		if err := db.SetSetting(siteID, k, v); err != nil {
			return fmt.Errorf("setting setting %q: %w", k, err)
		}
	}

	catMap := make(map[int64]int64)
	for _, c := range exp.Categories {
		created, err := db.CreateCategory(c.Name, c.Slug, c.Description, siteID, c.ParentID, 0)
		if err != nil {
			return fmt.Errorf("creating category %q: %w", c.Name, err)
		}
		catMap[c.ID] = created.ID
	}

	tagMap := make(map[int64]int64)
	for _, t := range exp.Tags {
		created, err := db.CreateTag(t.Name, t.Slug, siteID)
		if err != nil {
			return fmt.Errorf("creating tag %q: %w", t.Name, err)
		}
		tagMap[t.ID] = created.ID
	}

	for _, pe := range exp.Pages {
		pe.SiteID = siteID
		pe.AuthorID = userID

		created, err := db.CreatePage(&pe.Page)
		if err != nil {
			return fmt.Errorf("creating page %q: %w", pe.Title, err)
		}

		var catIDs []int64
		for _, oldID := range pe.CategoryIDs {
			if newID, ok := catMap[oldID]; ok {
				catIDs = append(catIDs, newID)
			}
		}
		if len(catIDs) > 0 {
			if err := db.SetPageCategories(created.ID, catIDs); err != nil {
				return fmt.Errorf("setting page categories for %q: %w", pe.Title, err)
			}
		}

		var tagIDs []int64
		for _, oldID := range pe.TagIDs {
			if newID, ok := tagMap[oldID]; ok {
				tagIDs = append(tagIDs, newID)
			}
		}
		if len(tagIDs) > 0 {
			if err := db.SetPageTags(created.ID, tagIDs); err != nil {
				return fmt.Errorf("setting page tags for %q: %w", pe.Title, err)
			}
		}
	}

	for _, n := range exp.Navbars {
		n.SiteID = siteID
		_, err := db.CreateNavbar(n.Name, siteID, "")
		if err != nil {
			return fmt.Errorf("creating navbar %q: %w", n.Name, err)
		}
	}

	for _, s := range exp.Sidebars {
		s.SiteID = siteID
		_, err := db.CreateSidebar(s.Name, s.Content, s.Type, siteID, int64(s.SortOrder))
		if err != nil {
			return fmt.Errorf("creating sidebar %q: %w", s.Name, err)
		}
	}

	return nil
}
