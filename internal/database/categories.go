package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreateCategory(name, slug, description string, siteID int64, parentID *int64, sortOrder int) (*models.Category, error) {
	c := &models.Category{}
	err := db.QueryRowQ(
		`INSERT INTO categories (site_id, name, slug, description, parent_id, sort_order)
		 VALUES (?, ?, ?, ?, ?, ?)
		 RETURNING id, site_id, name, slug, description, parent_id, sort_order`,
		siteID, name, slug, description, parentID, sortOrder,
	).Scan(&c.ID, &c.SiteID, &c.Name, &c.Slug, &c.Description, &c.ParentID, &c.SortOrder)
	if err != nil {
		return nil, fmt.Errorf("creating category: %w", err)
	}
	return c, nil
}

func (db *DB) GetCategory(id int64) (*models.Category, error) {
	c := &models.Category{}
	err := db.QueryRowQ(
		`SELECT id, site_id, name, slug, description, parent_id, sort_order
		 FROM categories WHERE id = ?`, id,
	).Scan(&c.ID, &c.SiteID, &c.Name, &c.Slug, &c.Description, &c.ParentID, &c.SortOrder)
	if err != nil {
		return nil, fmt.Errorf("getting category: %w", err)
	}
	return c, nil
}

func (db *DB) ListCategories(siteID int64) ([]models.Category, error) {
	rows, err := db.QueryQ(
		`SELECT id, site_id, name, slug, description, parent_id, sort_order
		 FROM categories WHERE site_id = ? ORDER BY sort_order, name`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing categories: %w", err)
	}
	defer rows.Close()

	var cats []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.SiteID, &c.Name, &c.Slug, &c.Description, &c.ParentID, &c.SortOrder); err != nil {
			return nil, fmt.Errorf("scanning category: %w", err)
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func (db *DB) UpdateCategory(id int64, name, slug, description string, parentID *int64, sortOrder int) error {
	_, err := db.ExecQ(
		`UPDATE categories SET name=?, slug=?, description=?, parent_id=?, sort_order=? WHERE id=?`,
		name, slug, description, parentID, sortOrder, id,
	)
	if err != nil {
		return fmt.Errorf("updating category: %w", err)
	}
	return nil
}

func (db *DB) UpdateCategorySortOrder(id int64, sortOrder int) error {
	_, err := db.ExecQ(`UPDATE categories SET sort_order=? WHERE id=?`, sortOrder, id)
	if err != nil {
		return fmt.Errorf("updating category sort order: %w", err)
	}
	return nil
}

func (db *DB) DeleteCategory(id int64) error {
	if _, err := db.ExecQ("DELETE FROM page_categories WHERE category_id = ?", id); err != nil {
		return fmt.Errorf("deleting page category associations: %w", err)
	}
	_, err := db.ExecQ("DELETE FROM categories WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting category: %w", err)
	}
	return nil
}

func (db *DB) ListContentByCategory(siteID int64, slug string) ([]models.Page, error) {
	rows, err := db.QueryQ(
		`SELECT p.id, p.site_id, p.type, p.title, p.slug, p.path, p.is_home,
		        p.content, p.featured_media_id, p.gallery_id, p.gallery_type, p.author_id,
		        p.status, p.template, p.show_navbar, p.sidebar_mode, p.sidebar_pos, p.blog_style, p.posts_per_page, p.published_at, p.created_at, p.updated_at, p.meta
		 FROM pages p
		 JOIN page_categories pc ON p.id = pc.page_id
		 JOIN categories c ON pc.category_id = c.id
		 WHERE p.site_id = ? AND c.slug = ? AND p.status = 'published'
		 ORDER BY p.published_at DESC`, siteID, slug,
	)
	if err != nil {
		return nil, fmt.Errorf("listing content by category: %w", err)
	}
	defer rows.Close()

	var pages []models.Page
	for rows.Next() {
		var p models.Page
		if err := rows.Scan(&p.ID, &p.SiteID, &p.Type, &p.Title, &p.Slug,
			&p.Path, &p.IsHome,
			&p.Content, &p.FeaturedMediaID, &p.GalleryID, &p.GalleryType, &p.AuthorID,
			&p.Status, &p.Template, &p.ShowNavbar, &p.SidebarMode, &p.SidebarPos, &p.BlogStyle, &p.PostsPerPage, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt, &p.Meta); err != nil {
			return nil, fmt.Errorf("scanning content page: %w", err)
		}
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

func (db *DB) ListPostsByCategory(siteID int64, slug string, offset, limit int) ([]models.Page, error) {
	rows, err := db.QueryQ(
		`SELECT p.id, p.site_id, p.type, p.title, p.slug, p.path, p.is_home,
		        p.content, p.featured_media_id, p.gallery_id, p.gallery_type, p.author_id,
		        p.status, p.template, p.show_navbar, p.sidebar_mode, p.sidebar_pos, p.blog_style, p.posts_per_page, p.published_at, p.created_at, p.updated_at, p.meta
		 FROM pages p
		 JOIN page_categories pc ON p.id = pc.page_id
		 JOIN categories c ON pc.category_id = c.id
		 WHERE p.site_id = ? AND c.slug = ? AND p.type = 'post' AND p.status = 'published'
		 ORDER BY p.published_at DESC LIMIT ? OFFSET ?`, siteID, slug, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("listing posts by category: %w", err)
	}
	defer rows.Close()

	var pages []models.Page
	for rows.Next() {
		var p models.Page
		if err := rows.Scan(&p.ID, &p.SiteID, &p.Type, &p.Title, &p.Slug,
			&p.Path, &p.IsHome,
			&p.Content, &p.FeaturedMediaID, &p.GalleryID, &p.GalleryType, &p.AuthorID,
			&p.Status, &p.Template, &p.ShowNavbar, &p.SidebarMode, &p.SidebarPos, &p.BlogStyle, &p.PostsPerPage, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt, &p.Meta); err != nil {
			return nil, fmt.Errorf("scanning post page: %w", err)
		}
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

func (db *DB) ListPostsByTag(siteID int64, slug string, offset, limit int) ([]models.Page, error) {
	rows, err := db.QueryQ(
		`SELECT p.id, p.site_id, p.type, p.title, p.slug, p.path, p.is_home,
		        p.content, p.featured_media_id, p.gallery_id, p.gallery_type, p.author_id,
		        p.status, p.template, p.show_navbar, p.sidebar_mode, p.sidebar_pos, p.blog_style, p.posts_per_page, p.published_at, p.created_at, p.updated_at, p.meta
		 FROM pages p
		 JOIN page_tags pt ON p.id = pt.page_id
		 JOIN tags t ON pt.tag_id = t.id
		 WHERE p.site_id = ? AND t.slug = ? AND p.type = 'post' AND p.status = 'published'
		 ORDER BY p.published_at DESC LIMIT ? OFFSET ?`, siteID, slug, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("listing posts by tag: %w", err)
	}
	defer rows.Close()

	var pages []models.Page
	for rows.Next() {
		var p models.Page
		if err := rows.Scan(&p.ID, &p.SiteID, &p.Type, &p.Title, &p.Slug,
			&p.Path, &p.IsHome,
			&p.Content, &p.FeaturedMediaID, &p.GalleryID, &p.GalleryType, &p.AuthorID,
			&p.Status, &p.Template, &p.ShowNavbar, &p.SidebarMode, &p.SidebarPos, &p.BlogStyle, &p.PostsPerPage, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt, &p.Meta); err != nil {
			return nil, fmt.Errorf("scanning tag post: %w", err)
		}
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

func (db *DB) ListContentByCategories(siteID int64, slugs []string) (map[string][]models.Page, error) {
	if len(slugs) == 0 {
		return nil, nil
	}
	q := `SELECT c.slug, p.id, p.site_id, p.type, p.title, p.slug, p.path, p.is_home,
		        p.content, p.featured_media_id, p.gallery_id, p.gallery_type, p.author_id,
		        p.status, p.template, p.show_navbar, p.sidebar_mode, p.sidebar_pos, p.blog_style, p.posts_per_page, p.published_at, p.created_at, p.updated_at, p.meta
		 FROM pages p
		 JOIN page_categories pc ON p.id = pc.page_id
		 JOIN categories c ON pc.category_id = c.id
		 WHERE p.site_id = ? AND c.slug IN (`
	args := make([]any, 0, len(slugs)+1)
	args = append(args, siteID)
	for i, slug := range slugs {
		if i > 0 {
			q += ", "
		}
		q += "?"
		args = append(args, slug)
	}
	q += `) AND p.status = 'published' ORDER BY c.slug, p.published_at DESC`
	rows, err := db.QueryQ(q, args...)
	if err != nil {
		return nil, fmt.Errorf("listing content by categories: %w", err)
	}
	defer rows.Close()

	result := make(map[string][]models.Page)
	for rows.Next() {
		var slug string
		var p models.Page
		if err := rows.Scan(&slug, &p.ID, &p.SiteID, &p.Type, &p.Title, &p.Slug,
			&p.Path, &p.IsHome,
			&p.Content, &p.FeaturedMediaID, &p.GalleryID, &p.GalleryType, &p.AuthorID,
			&p.Status, &p.Template, &p.ShowNavbar, &p.SidebarMode, &p.SidebarPos, &p.BlogStyle, &p.PostsPerPage, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt, &p.Meta); err != nil {
			return nil, fmt.Errorf("scanning content page: %w", err)
		}
		result[slug] = append(result[slug], p)
	}
	return result, rows.Err()
}

func (db *DB) ListCategoriesWithContent(siteID int64) ([]models.CategoryWithContent, error) {
	cats, err := db.ListCategories(siteID)
	if err != nil {
		return nil, fmt.Errorf("listing categories: %w", err)
	}
	if len(cats) == 0 {
		return nil, nil
	}

	slugs := make([]string, len(cats))
	for i, c := range cats {
		slugs[i] = c.Slug
	}
	contentMap, err := db.ListContentByCategories(siteID, slugs)
	if err != nil {
		return nil, fmt.Errorf("listing content by categories: %w", err)
	}

	var result []models.CategoryWithContent
	for _, c := range cats {
		content := contentMap[c.Slug]
		if len(content) > 0 {
			result = append(result, models.CategoryWithContent{
				Category: c,
				Content:  content,
			})
		}
	}
	return result, nil
}
