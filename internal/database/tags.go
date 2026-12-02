package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreateTag(name, slug string, siteID int64) (*models.Tag, error) {
	t := &models.Tag{}
	err := db.QueryRowQ(
		`INSERT INTO tags (site_id, name, slug)
		 VALUES (?, ?, ?)
		 RETURNING id, site_id, name, slug`,
		siteID, name, slug,
	).Scan(&t.ID, &t.SiteID, &t.Name, &t.Slug)
	if err != nil {
		return nil, fmt.Errorf("creating tag: %w", err)
	}
	return t, nil
}

func (db *DB) GetTag(id int64) (*models.Tag, error) {
	t := &models.Tag{}
	err := db.QueryRowQ(
		`SELECT id, site_id, name, slug
		 FROM tags WHERE id = ?`, id,
	).Scan(&t.ID, &t.SiteID, &t.Name, &t.Slug)
	if err != nil {
		return nil, fmt.Errorf("getting tag: %w", err)
	}
	return t, nil
}

func (db *DB) GetTagForSite(siteID, id int64) (*models.Tag, error) {
	t := &models.Tag{}
	err := db.QueryRowQ(
		`SELECT id, site_id, name, slug
		 FROM tags WHERE id = ? AND site_id = ?`, id, siteID,
	).Scan(&t.ID, &t.SiteID, &t.Name, &t.Slug)
	if err != nil {
		return nil, fmt.Errorf("getting tag: %w", err)
	}
	return t, nil
}

func (db *DB) ListTags(siteID int64) ([]models.Tag, error) {
	rows, err := db.QueryQ(
		`SELECT id, site_id, name, slug
		 FROM tags WHERE site_id = ? ORDER BY name`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing tags: %w", err)
	}
	defer rows.Close()

	var tags []models.Tag
	for rows.Next() {
		var t models.Tag
		if err := rows.Scan(&t.ID, &t.SiteID, &t.Name, &t.Slug); err != nil {
			return nil, fmt.Errorf("scanning tag: %w", err)
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (db *DB) ListUsedTags(siteID int64) ([]models.Tag, error) {
	rows, err := db.QueryQ(
		`SELECT DISTINCT t.id, t.site_id, t.name, t.slug
		 FROM tags t
		 JOIN page_tags pt ON pt.tag_id = t.id
		 JOIN pages p ON p.id = pt.page_id
		 WHERE t.site_id = ? AND p.type = 'post' AND p.status = 'published'
		 ORDER BY t.name`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing used tags: %w", err)
	}
	defer rows.Close()

	var tags []models.Tag
	for rows.Next() {
		var t models.Tag
		if err := rows.Scan(&t.ID, &t.SiteID, &t.Name, &t.Slug); err != nil {
			return nil, fmt.Errorf("scanning used tag: %w", err)
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (db *DB) UpdateTag(id int64, name, slug string) error {
	_, err := db.ExecQ("UPDATE tags SET name=?, slug=? WHERE id=?", name, slug, id)
	if err != nil {
		return fmt.Errorf("updating tag: %w", err)
	}
	return nil
}

func (db *DB) DeleteTag(id int64) error {
	if _, err := db.ExecQ("DELETE FROM page_tags WHERE tag_id = ?", id); err != nil {
		return fmt.Errorf("deleting page tag associations: %w", err)
	}
	_, err := db.ExecQ("DELETE FROM tags WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting tag: %w", err)
	}
	return nil
}
