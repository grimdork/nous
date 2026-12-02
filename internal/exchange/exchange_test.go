package exchange

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWXRParseFull(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "full.xml")
	wxr := `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:wp="http://wordpress.org/export/1.2/" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:dc="http://purl.org/dc/elements/1.1/">
<channel>
<title/>
<wp:category><wp:term_id>1</wp:term_id><wp:category_nicename>tech</wp:category_nicename><wp:cat_name>Tech</wp:cat_name></wp:category>
<wp:tag><wp:term_id>1</wp:term_id><wp:tag_slug>golang</wp:tag_slug><wp:tag_name>Golang</wp:tag_name></wp:tag>
<wp:tag><wp:term_id>2</wp:term_id><wp:tag_slug>testing</wp:tag_slug><wp:tag_name>Testing</wp:tag_name></wp:tag>

<!-- item 1: page with explicit slug -->
<item>
<title>About</title>
<wp:post_type>page</wp:post_type>
<wp:post_name>about-us</wp:post_name>
<wp:status>publish</wp:status>
<content:encoded><![CDATA[<p>About page</p>]]></content:encoded>
</item>

<!-- item 2: post with category and tag -->
<item>
<title>Hello World</title>
<wp:post_type>post</wp:post_type>
<wp:status>publish</wp:status>
<wp:post_date>2024-03-15 10:30:00</wp:post_date>
<content:encoded><![CDATA[<p>Hello</p>]]></content:encoded>
<category domain="category" nicename="tech">Tech</category>
<category domain="post_tag" nicename="golang">Golang</category>
</item>

<!-- item 3: private post (maps to draft) -->
<item>
<title>Draft Post</title>
<wp:post_type>post</wp:post_type>
<wp:status>private</wp:status>
<content:encoded><![CDATA[<p>Draft</p>]]></content:encoded>
</item>

<!-- item 4: empty content, uses description fallback -->
<item>
<title>Desc Only</title>
<wp:post_type>post</wp:post_type>
<wp:status>draft</wp:status>
<description>Fallback description</description>
</item>

<!-- item 5: unsupported type, should be skipped -->
<item>
<title>Attachment</title>
<wp:post_type>attachment</wp:post_type>
<wp:status>publish</wp:status>
</item>

<!-- item 6: post with tag but no category -->
<item>
<title>Tag Only</title>
<wp:post_type>post</wp:post_type>
<wp:post_name>tag-only</wp:post_name>
<wp:status>publish</wp:status>
<content:encoded><![CDATA[<p>Tag</p>]]></content:encoded>
<category domain="post_tag" nicename="testing">Testing</category>
</item>
</channel>
</rss>`
	if err := os.WriteFile(path, []byte(wxr), 0644); err != nil {
		t.Fatal(err)
	}

	db := newTestDB(t)
	u, _ := db.CreateUser("admin@test.com", "hash", "Admin", "admin")

	if err := ImportWXR(db, 0, path, u.ID); err != nil {
		t.Fatalf("importing WXR: %s", err)
	}

	sites, _ := db.ListSites()
	if len(sites) != 1 {
		t.Fatalf("expected 1 site, got %d", len(sites))
	}
	if sites[0].Name != "Imported Site" {
		t.Fatalf("expected 'Imported Site' fallback, got %s", sites[0].Name)
	}

	pages, _ := db.ListPages(sites[0].ID, "", "", 0, 50)
	if len(pages) != 5 {
		t.Fatalf("expected 5 pages, got %d", len(pages))
	}

	var about, hello, draft, descOnly, tagOnly bool
	for _, p := range pages {
		switch p.Title {
		case "About":
			about = true
			if p.Slug != "about-us" {
				t.Fatalf("expected slug 'about-us', got %s", p.Slug)
			}
			if p.Type != "page" {
				t.Fatalf("expected type page, got %s", p.Type)
			}
			if p.Status != "published" {
				t.Fatalf("expected published, got %s", p.Status)
			}
		case "Hello World":
			hello = true
			if p.Slug != "hello-world" {
				t.Fatalf("expected slug 'hello-world', got %s", p.Slug)
			}
			if p.Status != "published" {
				t.Fatalf("expected published, got %s", p.Status)
			}
			if p.PublishedAt == nil || p.PublishedAt.Year() != 2024 {
				t.Fatalf("expected published date 2024, got %v", p.PublishedAt)
			}
		case "Draft Post":
			draft = true
			if p.Status != "draft" {
				t.Fatalf("expected draft, got %s", p.Status)
			}
		case "Desc Only":
			descOnly = true
			if p.Content != "Fallback description" {
				t.Fatalf("expected fallback description, got %s", p.Content)
			}
			if p.Status != "draft" {
				t.Fatalf("expected draft, got %s", p.Status)
			}
		case "Tag Only":
			tagOnly = true
			if p.Slug != "tag-only" {
				t.Fatalf("expected slug 'tag-only', got %s", p.Slug)
			}
		}
	}
	if !about {
		t.Fatal("expected About page")
	}
	if !hello {
		t.Fatal("expected Hello World post")
	}
	if !draft {
		t.Fatal("expected Draft Post")
	}
	if !descOnly {
		t.Fatal("expected Desc Only post")
	}
	if !tagOnly {
		t.Fatal("expected Tag Only post")
	}

	cats, _ := db.ListCategories(sites[0].ID)
	if len(cats) != 1 {
		t.Fatalf("expected 1 category, got %d", len(cats))
	}
	if cats[0].Name != "Tech" {
		t.Fatalf("expected Tech, got %s", cats[0].Name)
	}

	tags, _ := db.ListTags(sites[0].ID)
	if len(tags) != 2 {
		t.Fatalf("expected 2 tags, got %d", len(tags))
	}

	for _, p := range pages {
		if p.Title == "Hello World" {
			pageCats, _ := db.GetPageCategories(p.ID)
			if len(pageCats) != 1 {
				t.Fatalf("expected 1 category on Hello World, got %d", len(pageCats))
			}
			pageTags, _ := db.GetPageTags(p.ID)
			if len(pageTags) != 1 {
				t.Fatalf("expected 1 tag on Hello World, got %d", len(pageTags))
			}
		}
		if p.Title == "Tag Only" {
			pageTags, _ := db.GetPageTags(p.ID)
			if len(pageTags) != 1 {
				t.Fatalf("expected 1 tag on Tag Only, got %d", len(pageTags))
			}
		}
	}
}

func TestWXRParse(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.xml")
	wxr := `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:wp="http://wordpress.org/export/1.2/" xmlns:content="http://purl.org/rss/1.0/modules/content/">
<channel>
<title>Test Blog</title>
<wp:category><wp:term_id>1</wp:term_id><wp:category_nicename>tech</wp:category_nicename><wp:cat_name>Technology</wp:cat_name></wp:category>
<wp:tag><wp:term_id>1</wp:term_id><wp:tag_slug>golang</wp:tag_slug><wp:tag_name>Golang</wp:tag_name></wp:tag>
<item>
<title>Hello World</title>
<wp:post_type>post</wp:post_type>
<wp:status>publish</wp:status>
<content:encoded><![CDATA[<p>Hello</p>]]></content:encoded>
<category domain="category" nicename="tech">Technology</category>
</item>
</channel>
</rss>`
	if err := os.WriteFile(path, []byte(wxr), 0644); err != nil {
		t.Fatal(err)
	}

	db := newTestDB(t)
	u, _ := db.CreateUser("admin@test.com", "hash", "Admin", "admin")

	if err := ImportWXR(db, 0, path, u.ID); err != nil {
		t.Fatalf("importing WXR: %s", err)
	}

	pages, _ := db.ListPages(1, "", "", 0, 50)
	if len(pages) != 1 {
		t.Fatalf("expected 1 page, got %d", len(pages))
	}
	if pages[0].Title != "Hello World" {
		t.Fatalf("expected 'Hello World', got %s", pages[0].Title)
	}

	cats, _ := db.ListCategories(1)
	if len(cats) != 1 {
		t.Fatalf("expected 1 category, got %d", len(cats))
	}
	if cats[0].Name != "Technology" {
		t.Fatalf("expected Technology, got %s", cats[0].Name)
	}

	tags, _ := db.ListTags(1)
	if len(tags) != 1 {
		t.Fatalf("expected 1 tag, got %d", len(tags))
	}
	if tags[0].Name != "Golang" {
		t.Fatalf("expected Golang, got %s", tags[0].Name)
	}
}
