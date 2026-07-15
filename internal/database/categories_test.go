package database

import (
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestCreateAndGetCategory(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)
	cat, err := db.CreateCategory("Technology", "tech", "Tech stuff", site.ID, nil, 0)

	if err != nil {
		t.Fatal(err)
	}

	got, err := db.GetCategory(site.ID, cat.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Technology" {
		t.Fatalf("expected Technology, got %s", got.Name)
	}
}

func TestListCategories(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	db.CreateCategory("C1", "c1", "", site.ID, nil, 0)
	db.CreateCategory("C2", "c2", "", site.ID, nil, 0)

	cats, err := db.ListCategories(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 2 {
		t.Fatalf("expected 2 categories, got %d", len(cats))
	}
}

func TestUpdateCategory(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	cat, _ := db.CreateCategory("Old", "old", "", site.ID, nil, 0)
	if err := db.UpdateCategory(site.ID, cat.ID, "New", "new", "updated", nil, 0); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetCategory(site.ID, cat.ID)
	if got.Name != "New" || got.Slug != "new" {
		t.Fatalf("expected New/new, got %s/%s", got.Name, got.Slug)
	}
}

func TestUpdateCategorySortOrder(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	cat, _ := db.CreateCategory("C", "c", "", site.ID, nil, 5)
	if err := db.UpdateCategorySortOrder(site.ID, cat.ID, 10); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetCategory(site.ID, cat.ID)
	if got.SortOrder != 10 {
		t.Fatalf("expected sort_order 10, got %d", got.SortOrder)
	}
}

func TestListContentByCategory(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	cat, _ := db.CreateCategory("Tech", "tech", "", site.ID, nil, 0)
	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Post", Slug: "post",
		Content: "Content", Status: "published", AuthorID: u.ID, Template: "default",
	})
	db.SetPageCategories(page.ID, []int64{cat.ID})

	pages, err := db.ListContentByCategory(site.ID, "tech")
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 {
		t.Fatalf("expected 1 page, got %d", len(pages))
	}
	if pages[0].Title != "Post" {
		t.Fatalf("expected Post, got %s", pages[0].Title)
	}
}

func TestListPostsByCategory(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	cat, _ := db.CreateCategory("News", "news", "", site.ID, nil, 0)
	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "News Post", Slug: "news-post",
		Content: "Content", Status: "published", AuthorID: u.ID, Template: "default",
	})
	db.SetPageCategories(page.ID, []int64{cat.ID})

	posts, err := db.ListPostsByCategory(site.ID, "news", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(posts))
	}
}

func TestListPostsByTag(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	tag, _ := db.CreateTag("golang", "golang", site.ID)
	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Go Post", Slug: "go-post",
		Content: "Content", Status: "published", AuthorID: u.ID, Template: "default",
	})
	db.SetPageTags(page.ID, []int64{tag.ID})

	posts, err := db.ListPostsByTag(site.ID, "golang", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(posts))
	}
}

func TestListContentByCategories(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	c1, _ := db.CreateCategory("Tech", "tech", "", site.ID, nil, 0)
	c2, _ := db.CreateCategory("Design", "design", "", site.ID, nil, 0)
	p1, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Tech Post", Slug: "tech-post",
		Content: "Content", Status: "published", AuthorID: u.ID, Template: "default",
	})
	p2, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Design Post", Slug: "design-post",
		Content: "Content", Status: "published", AuthorID: u.ID, Template: "default",
	})
	db.SetPageCategories(p1.ID, []int64{c1.ID})
	db.SetPageCategories(p2.ID, []int64{c2.ID})

	contentMap, err := db.ListContentByCategories(site.ID, []string{"tech", "design"})
	if err != nil {
		t.Fatal(err)
	}
	if len(contentMap["tech"]) != 1 {
		t.Fatalf("expected 1 tech page, got %d", len(contentMap["tech"]))
	}
	if len(contentMap["design"]) != 1 {
		t.Fatalf("expected 1 design page, got %d", len(contentMap["design"]))
	}
}

func TestListContentByCategoriesEmpty(t *testing.T) {
	db := newTestDB(t)

	result, err := db.ListContentByCategories(1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != nil {
		t.Fatal("expected nil for empty slugs")
	}
}

func TestListCategoriesWithContent(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	cat, _ := db.CreateCategory("Tech", "tech", "", site.ID, nil, 0)
	page, _ := db.CreatePage(&models.Page{
		SiteID: site.ID, Type: "post", Title: "Post", Slug: "post",
		Content: "Content", Status: "published", AuthorID: u.ID, Template: "default",
	})
	db.SetPageCategories(page.ID, []int64{cat.ID})

	result, err := db.ListCategoriesWithContent(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 category with content, got %d", len(result))
	}
	if result[0].Category.Slug != "tech" {
		t.Fatalf("expected tech, got %s", result[0].Category.Slug)
	}
	if len(result[0].Content) != 1 {
		t.Fatalf("expected 1 page, got %d", len(result[0].Content))
	}
}

func TestDeleteCategory(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)
	site := createTestSite(t, db, u.ID)

	cat, _ := db.CreateCategory("To Delete", "to-delete", "", site.ID, nil, 0)
	if err := db.DeleteCategory(site.ID, cat.ID); err != nil {
		t.Fatal(err)
	}

	_, err := db.GetCategory(site.ID, cat.ID)
	if err == nil {
		t.Fatal("expected error after delete")
	}
}
