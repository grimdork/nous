package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) ListPageAttachments(pageID int64) ([]models.PageAttachment, error) {
	rows, err := db.QueryQ(
		`SELECT id, page_id, media_id, title, sort_order
		 FROM page_attachments WHERE page_id = ? ORDER BY sort_order`, pageID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing page attachments: %w", err)
	}
	defer rows.Close()

	var items []models.PageAttachment
	for rows.Next() {
		var a models.PageAttachment
		if err := rows.Scan(&a.ID, &a.PageID, &a.MediaID, &a.Title, &a.SortOrder); err != nil {
			return nil, fmt.Errorf("scanning page attachment: %w", err)
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

func (db *DB) ListPageAttachmentsForSite(siteID, pageID int64) ([]models.PageAttachment, error) {
	rows, err := db.QueryQ(
		`SELECT pa.id, pa.page_id, pa.media_id, pa.title, pa.sort_order
		 FROM page_attachments pa JOIN pages p ON p.id = pa.page_id
		 WHERE pa.page_id = ? AND p.site_id = ? ORDER BY pa.sort_order`, pageID, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing site page attachments: %w", err)
	}
	defer rows.Close()
	var items []models.PageAttachment
	for rows.Next() {
		var a models.PageAttachment
		if err := rows.Scan(&a.ID, &a.PageID, &a.MediaID, &a.Title, &a.SortOrder); err != nil {
			return nil, fmt.Errorf("scanning site page attachment: %w", err)
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

func (db *DB) SetPageAttachments(pageID int64, attachments []models.PageAttachment) error {
	if _, err := db.ExecQ("DELETE FROM page_attachments WHERE page_id = ?", pageID); err != nil {
		return fmt.Errorf("clearing page attachments: %w", err)
	}
	for _, a := range attachments {
		if _, err := db.ExecQ(
			"INSERT INTO page_attachments (page_id, media_id, title, sort_order) VALUES (?, ?, ?, ?)",
			pageID, a.MediaID, a.Title, a.SortOrder,
		); err != nil {
			return fmt.Errorf("adding page attachment: %w", err)
		}
	}
	return nil
}

func (db *DB) SetPageAttachmentsForSite(siteID, pageID int64, attachments []models.PageAttachment) error {
	var exists int
	if err := db.QueryRowQ("SELECT COUNT(*) FROM pages WHERE id = ? AND site_id = ?", pageID, siteID).Scan(&exists); err != nil {
		return fmt.Errorf("checking site page: %w", err)
	}
	if exists == 0 {
		return fmt.Errorf("page not found")
	}
	for _, a := range attachments {
		var mediaExists int
		if err := db.QueryRowQ("SELECT COUNT(*) FROM media WHERE id = ? AND site_id = ?", a.MediaID, siteID).Scan(&mediaExists); err != nil {
			return fmt.Errorf("checking attachment media: %w", err)
		}
		if mediaExists == 0 {
			return fmt.Errorf("attachment media not found")
		}
	}
	return db.SetPageAttachments(pageID, attachments)
}
