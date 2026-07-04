package database

import "fmt"

func (db *DB) GetSetting(siteID int64, key string) (string, error) {
	var value string
	err := db.QueryRowQ(
		`SELECT value FROM site_settings WHERE site_id = ? AND key = ?`,
		siteID, key,
	).Scan(&value)
	if err != nil {
		return "", fmt.Errorf("getting setting: %w", err)
	}
	return value, nil
}

func (db *DB) SetSetting(siteID int64, key, value string) error {
	_, err := db.ExecQ(
		`INSERT INTO site_settings (site_id, key, value)
		 VALUES (?, ?, ?)
		 ON CONFLICT (site_id, key) DO UPDATE SET value = EXCLUDED.value`,
		siteID, key, value,
	)
	if err != nil {
		return fmt.Errorf("setting setting: %w", err)
	}
	return nil
}

func (db *DB) GetAllSettings(siteID int64) (map[string]string, error) {
	rows, err := db.QueryQ(
		`SELECT key, value FROM site_settings WHERE site_id = ?`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("getting all settings: %w", err)
	}
	defer rows.Close()

	settings := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("scanning setting: %w", err)
		}
		settings[key] = value
	}
	return settings, rows.Err()
}

func (db *DB) DeleteSetting(siteID int64, key string) error {
	_, err := db.ExecQ(
		`DELETE FROM site_settings WHERE site_id = ? AND key = ?`,
		siteID, key,
	)
	if err != nil {
		return fmt.Errorf("deleting setting: %w", err)
	}
	return nil
}
