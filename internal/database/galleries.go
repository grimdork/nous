package database

import (
	"database/sql"
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreateGallery(g *models.Gallery) (*models.Gallery, error) {
	created := &models.Gallery{}
	err := db.QueryRowQ(
		`INSERT INTO galleries (site_id, title, slug, description, thumbnail_id, comments_enabled)
		 VALUES (?, ?, ?, ?, ?, ?)
		 RETURNING id, site_id, title, slug, description, thumbnail_id, comments_enabled, created_at, updated_at`,
		g.SiteID, g.Title, g.Slug, g.Description, g.ThumbnailID, g.CommentsEnabled,
	).Scan(&created.ID, &created.SiteID, &created.Title, &created.Slug,
		&created.Description, &created.ThumbnailID, &created.CommentsEnabled,
		&created.CreatedAt, &created.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating gallery: %w", err)
	}
	return created, nil
}

func (db *DB) GetGallery(siteID, id int64) (*models.Gallery, error) {
	g := &models.Gallery{}
	err := db.QueryRowQ(
		`SELECT id, site_id, title, slug, description, thumbnail_id, comments_enabled, created_at, updated_at
		 FROM galleries WHERE id = ? AND site_id = ?`, id, siteID,
	).Scan(&g.ID, &g.SiteID, &g.Title, &g.Slug,
		&g.Description, &g.ThumbnailID, &g.CommentsEnabled,
		&g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting gallery: %w", err)
	}
	return g, nil
}

func (db *DB) ListGalleries(siteID int64) ([]models.Gallery, error) {
	rows, err := db.QueryQ(
		`SELECT id, site_id, title, slug, description, thumbnail_id, comments_enabled, created_at, updated_at
		 FROM galleries WHERE site_id = ? ORDER BY created_at DESC`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing galleries: %w", err)
	}
	defer rows.Close()

	var galleries []models.Gallery
	for rows.Next() {
		var g models.Gallery
		if err := rows.Scan(&g.ID, &g.SiteID, &g.Title, &g.Slug,
			&g.Description, &g.ThumbnailID, &g.CommentsEnabled,
			&g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning gallery: %w", err)
		}
		galleries = append(galleries, g)
	}
	return galleries, rows.Err()
}

func (db *DB) UpdateGallery(siteID int64, g *models.Gallery) error {
	_, err := db.ExecQ(
		`UPDATE galleries SET title=?, slug=?, description=?, thumbnail_id=?, comments_enabled=?, updated_at=?
		 WHERE id=? AND site_id=?`,
		g.Title, g.Slug, g.Description, g.ThumbnailID, g.CommentsEnabled, models.TimestampNow(), g.ID, siteID,
	)
	if err != nil {
		return fmt.Errorf("updating gallery: %w", err)
	}
	return nil
}

func (db *DB) DeleteGallery(siteID, id int64) error {
	_, err := db.ExecQ("DELETE FROM galleries WHERE id = ? AND site_id = ?", id, siteID)
	if err != nil {
		return fmt.Errorf("deleting gallery: %w", err)
	}
	return nil
}

func (db *DB) ListGalleryCategories(galleryID int64) ([]models.GalleryCategory, error) {
	rows, err := db.QueryQ(
		`SELECT id, gallery_id, parent_id, name, slug, sort_order
		 FROM gallery_categories WHERE gallery_id = ? ORDER BY sort_order, name`, galleryID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing gallery categories: %w", err)
	}
	defer rows.Close()

	var cats []models.GalleryCategory
	for rows.Next() {
		var gc models.GalleryCategory
		if err := rows.Scan(&gc.ID, &gc.GalleryID, &gc.ParentID, &gc.Name, &gc.Slug, &gc.SortOrder); err != nil {
			return nil, fmt.Errorf("scanning gallery category: %w", err)
		}
		cats = append(cats, gc)
	}
	return cats, rows.Err()
}

// Gallery media

func (db *DB) AddGalleryMedia(gm *models.GalleryMedia) (*models.GalleryMedia, error) {
	created := &models.GalleryMedia{}
	err := db.QueryRowQ(
		`INSERT INTO gallery_media (gallery_id, category_id, media_id, sort_order, caption)
		 VALUES (?, ?, ?, ?, ?)
		 RETURNING id, gallery_id, category_id, media_id, sort_order, caption`,
		gm.GalleryID, gm.CategoryID, gm.MediaID, gm.SortOrder, gm.Caption,
	).Scan(&created.ID, &created.GalleryID, &created.CategoryID,
		&created.MediaID, &created.SortOrder, &created.Caption)
	if err != nil {
		return nil, fmt.Errorf("adding gallery media: %w", err)
	}
	return created, nil
}

func (db *DB) ListGalleryMedia(galleryID int64, categoryID *int64) ([]models.GalleryMedia, error) {
	var rows *sql.Rows
	var err error

	if categoryID != nil {
		rows, err = db.QueryQ(
			`SELECT gm.id, gm.gallery_id, gm.category_id, gm.media_id, gm.sort_order, gm.caption, m.filename
			 FROM gallery_media gm
			 JOIN media m ON m.id = gm.media_id
			 WHERE gm.gallery_id = ? AND gm.category_id = ? ORDER BY gm.sort_order`, galleryID, *categoryID,
		)
	} else {
		rows, err = db.QueryQ(
			`SELECT gm.id, gm.gallery_id, gm.category_id, gm.media_id, gm.sort_order, gm.caption, m.filename
			 FROM gallery_media gm
			 JOIN media m ON m.id = gm.media_id
			 WHERE gm.gallery_id = ? ORDER BY gm.sort_order`, galleryID,
		)
	}

	if err != nil {
		return nil, fmt.Errorf("listing gallery media: %w", err)
	}
	defer rows.Close()

	var items []models.GalleryMedia
	for rows.Next() {
		var gm models.GalleryMedia
		if err := rows.Scan(&gm.ID, &gm.GalleryID, &gm.CategoryID, &gm.MediaID, &gm.SortOrder, &gm.Caption, &gm.Filename); err != nil {
			return nil, fmt.Errorf("scanning gallery media: %w", err)
		}
		items = append(items, gm)
	}
	return items, rows.Err()
}

func (db *DB) RemoveGalleryMedia(siteID, id int64) error {
	_, err := db.ExecQ(
		`DELETE FROM gallery_media WHERE id = ?
		 AND gallery_id IN (SELECT id FROM galleries WHERE site_id = ?)`,
		id, siteID,
	)
	if err != nil {
		return fmt.Errorf("removing gallery media: %w", err)
	}
	return nil
}
