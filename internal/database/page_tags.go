package database

import (
	"fmt"
	"strings"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) SetPageTags(pageID int64, tagIDs []int64) error {
	if _, err := db.ExecQ("DELETE FROM page_tags WHERE page_id = ?", pageID); err != nil {
		return fmt.Errorf("clearing page tags: %w", err)
	}
	for _, tid := range tagIDs {
		if _, err := db.ExecQ("INSERT INTO page_tags (page_id, tag_id) VALUES (?, ?)", pageID, tid); err != nil {
			return fmt.Errorf("adding page tag: %w", err)
		}
	}
	return nil
}

func (db *DB) GetPagesTags(pageIDs []int64) (map[int64][]int64, error) {
	if len(pageIDs) == 0 {
		return nil, nil
	}
	placeholders := make([]string, len(pageIDs))
	args := make([]any, len(pageIDs))
	for i, id := range pageIDs {
		placeholders[i] = "?"
		args[i] = id
	}
	query := fmt.Sprintf(
		`SELECT pt.page_id, pt.tag_id FROM page_tags pt WHERE pt.page_id IN (%s)`,
		strings.Join(placeholders, ","),
	)
	rows, err := db.QueryQ(query, args...)
	if err != nil {
		return nil, fmt.Errorf("batch loading page tags: %w", err)
	}
	defer rows.Close()

	result := make(map[int64][]int64)
	for rows.Next() {
		var pageID, tagID int64
		if err := rows.Scan(&pageID, &tagID); err != nil {
			return nil, fmt.Errorf("scanning page tag: %w", err)
		}
		result[pageID] = append(result[pageID], tagID)
	}
	return result, rows.Err()
}

func (db *DB) GetPageTags(pageID int64) ([]models.Tag, error) {
	rows, err := db.QueryQ(
		`SELECT t.id, t.site_id, t.name, t.slug
		 FROM tags t
		 JOIN page_tags pt ON pt.tag_id = t.id
		 WHERE pt.page_id = ?`, pageID,
	)
	if err != nil {
		return nil, fmt.Errorf("getting page tags: %w", err)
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
