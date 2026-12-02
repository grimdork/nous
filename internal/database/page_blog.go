package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

type ArchiveMonth struct {
	Month string
	Count int
}

func (db *DB) ListRecentPosts(siteID int64, limit int) ([]models.Page, error) {
	if limit <= 0 {
		limit = 5
	}
	rows, err := db.QueryQ(
		`SELECT `+pageColumns+`
		 FROM pages WHERE site_id = ? AND type = 'post' AND status = 'published' ORDER BY created_at DESC LIMIT ?`, siteID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("listing recent posts: %w", err)
	}
	defer rows.Close()

	var posts []models.Page
	for rows.Next() {
		var p models.Page
		if err := scanPage(rows, &p); err != nil {
			return nil, fmt.Errorf("scanning post: %w", err)
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (db *DB) GetArchiveMonths(siteID int64) ([]ArchiveMonth, error) {
	var dateFmt string
	if db.Driver == "pgx" {
		dateFmt = "TO_CHAR(published_at, 'YYYY-MM')"
	} else {
		dateFmt = "strftime('%Y-%m', published_at)"
	}
	rows, err := db.QueryQ(
		`SELECT `+dateFmt+` AS month, COUNT(*) AS cnt
		 FROM pages WHERE site_id = ? AND type = 'post' AND status = 'published' AND published_at IS NOT NULL
		 GROUP BY month ORDER BY month DESC`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("getting archive months: %w", err)
	}
	defer rows.Close()

	var months []ArchiveMonth
	for rows.Next() {
		var m ArchiveMonth
		if err := rows.Scan(&m.Month, &m.Count); err != nil {
			return nil, fmt.Errorf("scanning archive month: %w", err)
		}
		months = append(months, m)
	}
	return months, rows.Err()
}
