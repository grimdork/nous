package database

import (
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestCreateAndGetPage(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	page, err := db.CreatePage(&models.Page{
		SiteID:   site.ID,
		Type:     "page",
		Title:    "Test Page",
		Slug:     "test-page",
		Content:  "<p>Hello</p>",
		Status:   "draft",
		AuthorID: u.ID,
		Template: "default",
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.ID == 0 {
		t.Fatal("page id is 0")
	}
	if page.Title != "Test Page" {
		t.Fatalf("expected Test Page, got %s", page.Title)
	}

	got, err := db.GetPage(site.ID, page.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Slug != "test-page" {
		t.Fatalf("expected test-page, got %s", got.Slug)
	}
}

func TestGetPageBySlug(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.CreatePage(&models.Page{
		SiteID:   site.ID,
		Type:     "page",
		Title:    "About",
		Slug:     "about",
		Content:  "About us",
		Status:   "published",
		AuthorID: u.ID,
		Template: "default",
	})

	page, err := db.GetPageBySlug(site.ID, "about")
	if err != nil {
		t.Fatal(err)
	}
	if page.Slug != "about" {
		t.Fatalf("expected about, got %s", page.Slug)
	}
}

func TestListPages(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.CreatePage(&models.Page{SiteID: site.ID, Type: "page", Title: "P1", Slug: "p1", Status: "published", AuthorID: u.ID, Template: "default"})
	db.CreatePage(&models.Page{SiteID: site.ID, Type: "blog", Title: "P2", Slug: "p2", Status: "draft", AuthorID: u.ID, Template: "default"})

	pages, err := db.ListPages(site.ID, "", "", 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 {
		t.Fatalf("expected 2 pages, got %d", len(pages))
	}

	blogs, err := db.ListPages(site.ID, "blog", "", 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(blogs) != 1 {
		t.Fatalf("expected 1 blog page, got %d", len(blogs))
	}

	published, err := db.ListPages(site.ID, "", "published", 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(published) != 1 {
		t.Fatalf("expected 1 published page, got %d", len(published))
	}
}

func TestUpdatePage(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "page", Title: "Original", Slug: "orig",
		Status: "draft", AuthorID: u.ID, Template: "default",
	})

	page.Title = "Updated"
	page.Content = "New content"
	if err := db.UpdatePage(page); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetPage(site.ID, page.ID)
	if got.Title != "Updated" {
		t.Fatalf("expected Updated, got %s", got.Title)
	}
}

func TestDeletePage(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "page", Title: "To Delete", Slug: "to-delete",
		Status: "draft", AuthorID: u.ID, Template: "default",
	})

	if err := db.DeletePage(page.ID); err != nil {
		t.Fatal(err)
	}

	_, err := db.GetPage(site.ID, page.ID)
	if err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestPublishPage(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "blog", Title: "Post", Slug: "post",
		Status: "draft", AuthorID: u.ID, Template: "default",
	})

	if err := db.PublishPage(page.ID); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetPage(site.ID, page.ID)
	if got.Status != "published" {
		t.Fatalf("expected published, got %s", got.Status)
	}
	if got.PublishedAt == nil {
		t.Fatal("published_at should be set")
	}
}

func TestGetHomePage(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "page", Title: "Home", Slug: "home",
		IsHome: true, Content: "Welcome", Status: "published",
		AuthorID: u.ID, Template: "default",
	})

	home, err := db.GetHomePage(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if home.Title != "Home" {
		t.Fatalf("expected Home, got %s", home.Title)
	}
	if home.ID != page.ID {
		t.Fatalf("expected page id %d, got %d", page.ID, home.ID)
	}
}

func TestGetHomePageNotFound(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	_, err := db.GetHomePage(site.ID)
	if err == nil {
		t.Fatal("expected error when no home page exists")
	}
}

func TestGetPagesCategories(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	cat, _ := db.CreateCategory("Tech", "tech", "", site.ID, nil, 0)
	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Post", Slug: "post",
		Status: "draft", AuthorID: u.ID, Template: "default",
	})
	db.SetPageCategories(page.ID, []int64{cat.ID})

	catMap, err := db.GetPagesCategories([]int64{page.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(catMap[page.ID]) != 1 {
		t.Fatalf("expected 1 category, got %d", len(catMap[page.ID]))
	}
	if catMap[page.ID][0] != cat.ID {
		t.Fatalf("expected category id %d, got %d", cat.ID, catMap[page.ID][0])
	}
}

func TestGetPagesCategoriesEmpty(t *testing.T) {
	db := newTestDB(t)

	result, err := db.GetPagesCategories(nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Fatal("expected nil for empty IDs")
	}
}

func TestGetPagesTags(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	tag, _ := db.CreateTag("golang", "golang", site.ID)
	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Post", Slug: "post",
		Status: "draft", AuthorID: u.ID, Template: "default",
	})
	db.SetPageTags(page.ID, []int64{tag.ID})

	tagMap, err := db.GetPagesTags([]int64{page.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(tagMap[page.ID]) != 1 {
		t.Fatalf("expected 1 tag, got %d", len(tagMap[page.ID]))
	}
}

func TestGetPagesTagsEmpty(t *testing.T) {
	db := newTestDB(t)

	result, err := db.GetPagesTags(nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Fatal("expected nil for empty IDs")
	}
}

func TestListRecentPosts(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Post 1", Slug: "post-1",
		Content: "C1", Status: "published", AuthorID: u.ID, Template: "default",
	})
	db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Post 2", Slug: "post-2",
		Content: "C2", Status: "published", AuthorID: u.ID, Template: "default",
	})
	// Draft should not appear
	db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Draft", Slug: "draft",
		Content: "Draft", Status: "draft", AuthorID: u.ID, Template: "default",
	})

	posts, err := db.ListRecentPosts(site.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(posts))
	}
}

func TestGetArchiveMonths(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Post", Slug: "post",
		Status: "draft", AuthorID: u.ID, Template: "default",
	})
	db.PublishPage(page.ID)

	months, err := db.GetArchiveMonths(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(months) == 0 {
		t.Fatal("expected at least 1 archive month")
	}
}

func TestSetPageCategories(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)
	page, _ := db.CreatePage(&models.Page{SiteID: site.ID, Type: "page", Title: "P", Slug: "p", Status: "draft", AuthorID: u.ID, Template: "default"})
	cat, _ := db.CreateCategory("C", "c", "", site.ID, nil, 0)

	if err := db.SetPageCategories(page.ID, []int64{cat.ID}); err != nil {
		t.Fatal(err)
	}

	cats, err := db.GetPageCategories(page.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 1 {
		t.Fatalf("expected 1 category, got %d", len(cats))
	}
}

func TestSetPageTags(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)
	page, _ := db.CreatePage(&models.Page{SiteID: site.ID, Type: "page", Title: "P", Slug: "p", Status: "draft", AuthorID: u.ID, Template: "default"})
	tag, _ := db.CreateTag("T", "t", site.ID)

	if err := db.SetPageTags(page.ID, []int64{tag.ID}); err != nil {
		t.Fatal(err)
	}

	tags, err := db.GetPageTags(page.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 1 {
		t.Fatalf("expected 1 tag, got %d", len(tags))
	}
}
