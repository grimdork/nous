package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) PublishPage(id int64) error {
	now := models.TimestampNow()
	_, err := db.ExecQ(
		`UPDATE pages SET status='published', published_at=?, updated_at=? WHERE id=?`,
		now, now, id,
	)
	if err != nil {
		return fmt.Errorf("publishing page: %w", err)
	}
	return nil
}
