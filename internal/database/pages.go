package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreatePage(p *models.Page) (*models.Page, error) {
	created := &models.Page{}
	err := db.QueryRowQ(
		`INSERT INTO pages (site_id, type, title, slug, path, is_home, content, featured_media_id, gallery_id, gallery_type, author_id, status, template, attribution_profile_id, show_navbar, sidebar_mode, attachments_title, sidebar_pos, blog_style, posts_per_page, meta)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 RETURNING id, site_id, type, title, slug, path, is_home, content, featured_media_id, gallery_id, gallery_type, author_id, status, template, attribution_profile_id, show_navbar, sidebar_mode, attachments_title, sidebar_pos, blog_style, posts_per_page, meta, published_at, created_at, updated_at`,
		p.SiteID, p.Type, p.Title, p.Slug, p.Path, p.IsHome, p.Content, p.FeaturedMediaID, p.GalleryID, p.GalleryType, p.AuthorID, p.Status, p.Template, p.AttributionProfileID, p.ShowNavbar, p.SidebarMode, p.AttachmentsTitle, p.SidebarPos, p.BlogStyle, p.PostsPerPage, p.Meta,
	).Scan(&created.ID, &created.SiteID, &created.Type, &created.Title, &created.Slug,
		&created.Path, &created.IsHome,
		&created.Content, &created.FeaturedMediaID, &created.GalleryID, &created.GalleryType, &created.AuthorID,
		&created.Status, &created.Template, &created.AttributionProfileID, &created.ShowNavbar, &created.SidebarMode, &created.AttachmentsTitle, &created.SidebarPos, &created.BlogStyle, &created.PostsPerPage, &created.Meta, &created.PublishedAt, &created.CreatedAt, &created.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating page: %w", err)
	}
	if p.IsHome {
		if _, err := db.ExecQ("UPDATE pages SET is_home = 0 WHERE site_id = ? AND id != ? AND is_home = 1", p.SiteID, created.ID); err != nil {
			return nil, fmt.Errorf("clearing previous home page: %w", err)
		}
	}
	return created, nil
}

func (db *DB) GetPage(id int64) (*models.Page, error) {
	p := &models.Page{}
	err := db.QueryRowQ(
		`SELECT id, site_id, type, title, slug, path, is_home, content, featured_media_id, gallery_id, gallery_type, author_id, status, template, attribution_profile_id, show_navbar, sidebar_mode, attachments_title, sidebar_pos, blog_style, posts_per_page, meta, published_at, created_at, updated_at
		 FROM pages WHERE id = ?`, id,
	).Scan(&p.ID, &p.SiteID, &p.Type, &p.Title, &p.Slug,
		&p.Path, &p.IsHome,
		&p.Content, &p.FeaturedMediaID, &p.GalleryID, &p.GalleryType, &p.AuthorID,
		&p.Status, &p.Template, &p.AttributionProfileID, &p.ShowNavbar, &p.SidebarMode, &p.AttachmentsTitle, &p.SidebarPos, &p.BlogStyle, &p.PostsPerPage, &p.Meta, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting page: %w", err)
	}
	return p, nil
}

func (db *DB) GetPageBySlug(siteID int64, slug string) (*models.Page, error) {
	p := &models.Page{}
	err := db.QueryRowQ(
		`SELECT id, site_id, type, title, slug, path, is_home, content, featured_media_id, gallery_id, gallery_type, author_id, status, template, attribution_profile_id, show_navbar, sidebar_mode, attachments_title, sidebar_pos, blog_style, posts_per_page, meta, published_at, created_at, updated_at
		 FROM pages WHERE site_id = ? AND slug = ?`, siteID, slug,
	).Scan(&p.ID, &p.SiteID, &p.Type, &p.Title, &p.Slug,
		&p.Path, &p.IsHome,
		&p.Content, &p.FeaturedMediaID, &p.GalleryID, &p.GalleryType, &p.AuthorID,
		&p.Status, &p.Template, &p.AttributionProfileID, &p.ShowNavbar, &p.SidebarMode, &p.AttachmentsTitle, &p.SidebarPos, &p.BlogStyle, &p.PostsPerPage, &p.Meta, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting page by slug: %w", err)
	}
	return p, nil
}

func (db *DB) GetHomePage(siteID int64) (*models.Page, error) {
	p := &models.Page{}
	err := db.QueryRowQ(
		`SELECT id, site_id, type, title, slug, path, is_home, content, featured_media_id, gallery_id, gallery_type, author_id, status, template, attribution_profile_id, show_navbar, sidebar_mode, attachments_title, sidebar_pos, blog_style, posts_per_page, meta, published_at, created_at, updated_at
		 FROM pages WHERE site_id = ? AND is_home = 1 AND status = 'published' ORDER BY updated_at DESC LIMIT 1`, siteID,
	).Scan(&p.ID, &p.SiteID, &p.Type, &p.Title, &p.Slug,
		&p.Path, &p.IsHome,
		&p.Content, &p.FeaturedMediaID, &p.GalleryID, &p.GalleryType, &p.AuthorID,
		&p.Status, &p.Template, &p.AttributionProfileID, &p.ShowNavbar, &p.SidebarMode, &p.AttachmentsTitle, &p.SidebarPos, &p.BlogStyle, &p.PostsPerPage, &p.Meta, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting home page: %w", err)
	}
	return p, nil
}

func (db *DB) ListPages(siteID int64, pageType, status string, offset, limit int) ([]models.Page, error) {
	where := "site_id = ?"
	args := []any{siteID}

	if pageType != "" {
		where += " AND type = ?"
		args = append(args, pageType)
	}
	if status != "" {
		where += " AND status = ?"
		args = append(args, status)
	}

	if limit <= 0 {
		limit = 50
	}
	args = append(args, limit, offset)

	rows, err := db.QueryQ(
		`SELECT id, site_id, type, title, slug, path, is_home, content, featured_media_id, gallery_id, gallery_type, author_id, status, template, attribution_profile_id, show_navbar, sidebar_mode, attachments_title, sidebar_pos, blog_style, posts_per_page, meta, published_at, created_at, updated_at
		 FROM pages WHERE `+where+` ORDER BY is_home DESC, created_at DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, fmt.Errorf("listing pages: %w", err)
	}
	defer rows.Close()

	var pages []models.Page
	for rows.Next() {
		var p models.Page
		if err := rows.Scan(&p.ID, &p.SiteID, &p.Type, &p.Title, &p.Slug,
			&p.Path, &p.IsHome,
			&p.Content, &p.FeaturedMediaID, &p.GalleryID, &p.GalleryType, &p.AuthorID,
			&p.Status, &p.Template, &p.AttributionProfileID, &p.ShowNavbar, &p.SidebarMode, &p.AttachmentsTitle, &p.SidebarPos, &p.BlogStyle, &p.PostsPerPage, &p.Meta, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning page: %w", err)
		}
		pages = append(pages, p)
	}
	return pages, rows.Err()
}

func (db *DB) UpdatePage(p *models.Page) error {
	_, err := db.ExecQ(
		`UPDATE pages SET type=?, title=?, slug=?, path=?, is_home=?, content=?, featured_media_id=?, gallery_id=?, gallery_type=?, status=?, template=?, attribution_profile_id=?, show_navbar=?, sidebar_mode=?, attachments_title=?, sidebar_pos=?, blog_style=?, posts_per_page=?, meta=?, published_at=?, updated_at=?
		 WHERE id=?`,
		p.Type, p.Title, p.Slug, p.Path, p.IsHome, p.Content, p.FeaturedMediaID, p.GalleryID, p.GalleryType, p.Status, p.Template, p.AttributionProfileID, p.ShowNavbar, p.SidebarMode, p.AttachmentsTitle, p.SidebarPos, p.BlogStyle, p.PostsPerPage, p.Meta, p.PublishedAt, models.TimestampNow(), p.ID,
	)
	if err != nil {
		return fmt.Errorf("updating page: %w", err)
	}
	if p.IsHome {
		if _, err := db.ExecQ("UPDATE pages SET is_home = 0 WHERE site_id = ? AND id != ? AND is_home = 1", p.SiteID, p.ID); err != nil {
			return fmt.Errorf("clearing previous home page: %w", err)
		}
	}
	return nil
}

func (db *DB) DeletePage(id int64) error {
	_, err := db.ExecQ("DELETE FROM pages WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting page: %w", err)
	}
	return nil
}
