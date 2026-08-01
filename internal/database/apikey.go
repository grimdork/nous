package database

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreateAPIKey(userID, siteID int64, name string) (*models.APIKey, string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return nil, "", fmt.Errorf("generating key: %w", err)
	}
	secret := fmt.Sprintf("%x", buf)
	prefix := secret[:8]
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(secret)))

	key := &models.APIKey{}
	err := db.QueryRowQ(
		`INSERT INTO api_keys (user_id, site_id, key_prefix, secret_hash, name)
		 VALUES (?, ?, ?, ?, ?)
		 RETURNING id, user_id, site_id, key_prefix, name, enabled, last_used, created_at`,
		userID, siteID, prefix, hash, name,
	).Scan(&key.ID, &key.UserID, &key.SiteID, &key.KeyPrefix, &key.Name, &key.Enabled, &key.LastUsed, &key.CreatedAt)
	if err != nil {
		return nil, "", fmt.Errorf("creating API key: %w", err)
	}

	return key, prefix + secret[8:], nil
}

func (db *DB) GetAPIKeyBySecret(secret string) (*models.APIKey, error) {
	if len(secret) < 8 {
		return nil, fmt.Errorf("invalid key")
	}
	prefix := secret[:8]
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(secret)))

	key := &models.APIKey{}
	err := db.QueryRowQ(
		`SELECT id, user_id, site_id, key_prefix, secret_hash, name, enabled, last_used, created_at
		 FROM api_keys WHERE key_prefix = ? AND secret_hash = ? AND enabled = 1`, prefix, hash,
	).Scan(&key.ID, &key.UserID, &key.SiteID, &key.KeyPrefix, &key.SecretHash, &key.Name, &key.Enabled, &key.LastUsed, &key.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("invalid API key: %w", err)
	}

	if _, err := db.ExecQ("UPDATE api_keys SET last_used = ? WHERE id = ?", models.TimestampNow(), key.ID); err != nil {
		return nil, fmt.Errorf("updating API key last used time: %w", err)
	}

	return key, nil
}

func (db *DB) ListAPIKeys(siteID int64) ([]models.APIKey, error) {
	rows, err := db.QueryQ(
		`SELECT id, user_id, site_id, key_prefix, name, enabled, last_used, created_at
		 FROM api_keys WHERE site_id = ? ORDER BY created_at DESC`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing API keys: %w", err)
	}
	defer rows.Close()

	var keys []models.APIKey
	for rows.Next() {
		var k models.APIKey
		if err := rows.Scan(&k.ID, &k.UserID, &k.SiteID, &k.KeyPrefix, &k.Name, &k.Enabled, &k.LastUsed, &k.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning API key: %w", err)
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

func (db *DB) DeleteAPIKey(siteID, id int64) error {
	_, err := db.ExecQ("DELETE FROM api_keys WHERE id = ? AND site_id = ?", id, siteID)
	if err != nil {
		return fmt.Errorf("deleting API key: %w", err)
	}
	return nil
}

func (db *DB) ToggleAPIKey(siteID, id int64, enabled bool) error {
	val := 0
	if enabled {
		val = 1
	}
	_, err := db.ExecQ("UPDATE api_keys SET enabled = ? WHERE id = ? AND site_id = ?", val, id, siteID)
	if err != nil {
		return fmt.Errorf("toggling API key: %w", err)
	}
	return nil
}
