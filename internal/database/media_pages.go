package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

type PageMedia struct {
	PageID    int64  `json:"page_id"`
	MediaID   int64  `json:"media_id"`
	SortOrder int    `json:"sort_order"`
	Caption   string `json:"caption"`
}

func (db *DB) SetPageMedia(pageID int64, mediaIDs []int64) error {
	if _, err := db.ExecQ("DELETE FROM page_media WHERE page_id = ?", pageID); err != nil {
		return fmt.Errorf("clearing page media: %w", err)
	}
	for i, mid := range mediaIDs {
		if _, err := db.ExecQ(
			"INSERT INTO page_media (page_id, media_id, sort_order) VALUES (?, ?, ?)",
			pageID, mid, i,
		); err != nil {
			return fmt.Errorf("adding page media: %w", err)
		}
	}
	return nil
}

func (db *DB) GetPageMedia(pageID int64) ([]models.Media, error) {
	rows, err := db.QueryQ(
		`SELECT m.id, m.site_id, m.filename, m.original_name, m.path, m.mime_type,
		        m.size_bytes, m.width, m.height, m.thumbnail_path,
		        m.alt_text, m.description, m.uploaded_by, m.created_at
		 FROM media m
		 JOIN page_media pm ON pm.media_id = m.id
		 WHERE pm.page_id = ?
		 ORDER BY pm.sort_order`, pageID,
	)
	if err != nil {
		return nil, fmt.Errorf("getting page media: %w", err)
	}
	defer rows.Close()

	var items []models.Media
	for rows.Next() {
		var m models.Media
		if err := rows.Scan(&m.ID, &m.SiteID, &m.Filename, &m.OriginalName, &m.Path,
			&m.MimeType, &m.SizeBytes, &m.Width, &m.Height,
			&m.ThumbnailPath, &m.AltText, &m.Description, &m.UploadedBy, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning page media: %w", err)
		}
		items = append(items, m)
	}
	return items, rows.Err()
}
