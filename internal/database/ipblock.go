package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreateIPBlock(ip, reason string, expiresAt *models.Timestamp) (*models.IPBlock, error) {
	b := &models.IPBlock{}
	err := db.QueryRowQ(
		`INSERT INTO ip_blocks (ip, reason, expires_at) VALUES (?, ?, ?)
		 RETURNING ip, reason, blocked_at, expires_at`,
		ip, reason, expiresAt,
	).Scan(&b.IP, &b.Reason, &b.BlockedAt, &b.ExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("creating IP block: %w", err)
	}
	return b, nil
}

func (db *DB) GetActiveIPBlock(ip string) (*models.IPBlock, error) {
	now := models.TimestampNow()
	b := &models.IPBlock{}
	err := db.QueryRowQ(
		`SELECT ip, reason, blocked_at, expires_at FROM ip_blocks
		 WHERE ip = ? AND (expires_at IS NULL OR expires_at > ?)
		 ORDER BY blocked_at DESC LIMIT 1`, ip, now,
	).Scan(&b.IP, &b.Reason, &b.BlockedAt, &b.ExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("getting active IP block: %w", err)
	}
	return b, nil
}

func (db *DB) ListIPBlocks() ([]models.IPBlock, error) {
	rows, err := db.QueryQ(
		`SELECT ip, reason, blocked_at, expires_at FROM ip_blocks ORDER BY blocked_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing IP blocks: %w", err)
	}
	defer rows.Close()

	var blocks []models.IPBlock
	for rows.Next() {
		var b models.IPBlock
		if err := rows.Scan(&b.IP, &b.Reason, &b.BlockedAt, &b.ExpiresAt); err != nil {
			return nil, fmt.Errorf("scanning IP block: %w", err)
		}
		blocks = append(blocks, b)
	}
	return blocks, rows.Err()
}

func (db *DB) DeleteIPBlock(ip string) error {
	_, err := db.ExecQ("DELETE FROM ip_blocks WHERE ip = ?", ip)
	if err != nil {
		return fmt.Errorf("deleting IP block: %w", err)
	}
	return nil
}
