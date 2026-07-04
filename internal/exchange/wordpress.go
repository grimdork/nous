package exchange

import (
	"encoding/xml"
	"fmt"
	"html"
	"os"
	"strings"
	"time"

	"github.com/grimdork/nous/internal/database"
	"github.com/grimdork/nous/internal/models"
)

type wxrRSS struct {
	XMLName xml.Name   `xml:"rss"`
	Channel wxrChannel `xml:"channel"`
}

type wxrChannel struct {
	Title      string        `xml:"title"`
	Link       string        `xml:"link"`
	Categories []wxrCategory `xml:"http://wordpress.org/export/1.2/ category"`
	Tags       []wxrTag      `xml:"http://wordpress.org/export/1.2/ tag"`
	Items      []wxrItem     `xml:"item"`
}

type wxrCategory struct {
	TermID      int64  `xml:"http://wordpress.org/export/1.2/ term_id"`
	Slug        string `xml:"http://wordpress.org/export/1.2/ category_nicename"`
	Name        string `xml:"http://wordpress.org/export/1.2/ cat_name"`
	ParentSlug  string `xml:"http://wordpress.org/export/1.2/ category_parent"`
	Description string `xml:"http://wordpress.org/export/1.2/ category_description"`
}

type wxrTag struct {
	TermID int64  `xml:"http://wordpress.org/export/1.2/ term_id"`
	Slug   string `xml:"http://wordpress.org/export/1.2/ tag_slug"`
	Name   string `xml:"http://wordpress.org/export/1.2/ tag_name"`
}

type wxrItem struct {
	Title       string            `xml:"title"`
	Link        string            `xml:"link"`
	PubDate     string            `xml:"pubDate"`
	Creator     string            `xml:"http://purl.org/dc/elements/1.1/ creator"`
	Guid        string            `xml:"guid"`
	Description string            `xml:"description"`
	Content     string            `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
	Excerpt     string            `xml:"http://wordpress.org/export/1.2/excerpt/ encoded"`
	PostID      int64             `xml:"http://wordpress.org/export/1.2/ post_id"`
	PostDate    string            `xml:"http://wordpress.org/export/1.2/ post_date"`
	PostName    string            `xml:"http://wordpress.org/export/1.2/ post_name"`
	Status      string            `xml:"http://wordpress.org/export/1.2/ status"`
	PostType    string            `xml:"http://wordpress.org/export/1.2/ post_type"`
	MenuOrder   int               `xml:"http://wordpress.org/export/1.2/ menu_order"`
	Categories  []wxrItemCategory `xml:"category"`
}

type wxrItemCategory struct {
	Domain   string `xml:"domain,attr"`
	Nicename string `xml:"nicename,attr"`
	Value    string `xml:",chardata"`
}

func ImportWXR(db *database.DB, path string, userID int64) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening WXR file: %w", err)
	}
	defer f.Close()

	var rss wxrRSS
	dec := xml.NewDecoder(f)
	dec.Strict = false
	err = dec.Decode(&rss)
	if err != nil {
		return fmt.Errorf("decoding WXR XML: %w", err)
	}

	siteName := rss.Channel.Title
	if siteName == "" {
		siteName = "Imported Site"
	}

	site, err := db.EnsureDefaultSite(siteName, userID)
	if err != nil {
		return fmt.Errorf("ensuring site: %w", err)
	}
	siteID := site.ID

	catMap := make(map[string]int64)
	for _, wc := range rss.Channel.Categories {
		slug := wc.Slug
		if slug == "" {
			slug = models.Slugify(wc.Name)
		}
		created, err := db.CreateCategory(wc.Name, slug, wc.Description, siteID, nil, 0)
		if err != nil {
			return fmt.Errorf("creating category %q: %w", wc.Name, err)
		}
		catMap[slug] = created.ID
	}

	tagMap := make(map[string]int64)
	for _, wt := range rss.Channel.Tags {
		slug := wt.Slug
		if slug == "" {
			slug = models.Slugify(wt.Name)
		}
		created, err := db.CreateTag(wt.Name, slug, siteID)
		if err != nil {
			return fmt.Errorf("creating tag %q: %w", wt.Name, err)
		}
		tagMap[slug] = created.ID
	}

	for _, item := range rss.Channel.Items {
		if item.PostType != "post" && item.PostType != "page" {
			continue
		}

		slug := item.PostName
		if slug == "" {
			slug = models.Slugify(item.Title)
		}

		status := wpStatus(item.Status)
		content := html.UnescapeString(item.Content)
		if content == "" {
			content = html.UnescapeString(item.Description)
		}
		pageType := "page"
		if item.PostType == "post" {
			pageType = "post"
		}

		page := models.Page{
			SiteID:   siteID,
			Type:     pageType,
			Title:    html.UnescapeString(item.Title),
			Slug:     slug,
			Content:  content,
			AuthorID: userID,
			Status:   status,
		}

		created, err := db.CreatePage(&page)
		if err != nil {
			return fmt.Errorf("creating page %q: %w", item.Title, err)
		}

		var catIDs []int64
		for _, ic := range item.Categories {
			if ic.Domain == "category" {
				cSlug := ic.Nicename
				if cSlug == "" {
					cSlug = slugify(ic.Value)
				}
				if id, ok := catMap[cSlug]; ok {
					catIDs = append(catIDs, id)
				}
			}
		}
		if len(catIDs) > 0 {
			db.SetPageCategories(created.ID, catIDs)
		}

		var tagIDs []int64
		for _, ic := range item.Categories {
			if ic.Domain == "post_tag" {
				tSlug := ic.Nicename
				if tSlug == "" {
					tSlug = slugify(ic.Value)
				}
				if id, ok := tagMap[tSlug]; ok {
					tagIDs = append(tagIDs, id)
				}
			}
		}
		if len(tagIDs) > 0 {
			db.SetPageTags(created.ID, tagIDs)
		}

		if pubDate := parseWXRDate(item.PostDate, item.PubDate); pubDate != nil {
			db.ExecQ("UPDATE pages SET published_at = ? WHERE id = ?", *pubDate, created.ID)
		}
	}

	return nil
}

func wpStatus(s string) string {
	switch s {
	case "publish", "published":
		return "published"
	case "draft":
		return "draft"
	case "private":
		return "draft"
	default:
		return "draft"
	}
}

func parseWXRDate(postDate, pubDate string) *models.Timestamp {
	for _, s := range []string{postDate, pubDate} {
		if s == "" {
			continue
		}
		formats := []string{
			"2006-01-02 15:04:05",
			time.RFC1123Z,
			time.RFC1123,
			time.RFC3339,
			"Mon, 02 Jan 2006 15:04:05 -0700",
		}
		for _, f := range formats {
			t, err := time.Parse(f, s)
			if err == nil {
				ts := models.NewTimestamp(t.UTC())
				return &ts
			}
		}
	}
	return nil
}

func slugify(s string) string {
	var result strings.Builder
	for _, c := range strings.ToLower(s) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			result.WriteRune(c)
		} else if c == ' ' || c == '/' || c == '.' || c == ':' {
			result.WriteRune('-')
		}
	}
	slug := strings.Trim(result.String(), "-")
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	return slug
}
