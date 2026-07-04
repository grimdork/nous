package database

import (
	"fmt"
	"strings"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) SetPageCategories(pageID int64, categoryIDs []int64) error {
	if _, err := db.ExecQ("DELETE FROM page_categories WHERE page_id = ?", pageID); err != nil {
		return fmt.Errorf("clearing page categories: %w", err)
	}
	for _, cid := range categoryIDs {
		if _, err := db.ExecQ("INSERT INTO page_categories (page_id, category_id) VALUES (?, ?)", pageID, cid); err != nil {
			return fmt.Errorf("adding page category: %w", err)
		}
	}
	return nil
}

func (db *DB) GetPagesCategories(pageIDs []int64) (map[int64][]int64, error) {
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
		`SELECT pc.page_id, pc.category_id FROM page_categories pc WHERE pc.page_id IN (%s)`,
		strings.Join(placeholders, ","),
	)
	rows, err := db.QueryQ(query, args...)
	if err != nil {
		return nil, fmt.Errorf("batch loading page categories: %w", err)
	}
	defer rows.Close()

	result := make(map[int64][]int64)
	for rows.Next() {
		var pageID, catID int64
		if err := rows.Scan(&pageID, &catID); err != nil {
			return nil, fmt.Errorf("scanning page category: %w", err)
		}
		result[pageID] = append(result[pageID], catID)
	}
	return result, rows.Err()
}

func (db *DB) GetPageCategories(pageID int64) ([]models.Category, error) {
	rows, err := db.QueryQ(
		`SELECT c.id, c.site_id, c.name, c.slug, c.description, c.parent_id
		 FROM categories c
		 JOIN page_categories pc ON pc.category_id = c.id
		 WHERE pc.page_id = ?`, pageID,
	)
	if err != nil {
		return nil, fmt.Errorf("getting page categories: %w", err)
	}
	defer rows.Close()

	var cats []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.SiteID, &c.Name, &c.Slug, &c.Description, &c.ParentID); err != nil {
			return nil, fmt.Errorf("scanning category: %w", err)
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}
