package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreateSite(name, domain string, ownerID int64) (*models.Site, error) {
	s := &models.Site{}
	err := db.QueryRowQ(
		`INSERT INTO sites (name, domain, owner_id)
		 VALUES (?, ?, ?)
		 RETURNING id, name, domain, owner_id, theme, created_at`,
		name, domain, ownerID,
	).Scan(&s.ID, &s.Name, &s.Domain, &s.OwnerID, &s.Theme, &s.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating site: %w", err)
	}
	return s, nil
}

func (db *DB) GetSite(id int64) (*models.Site, error) {
	s := &models.Site{}
	err := db.QueryRowQ(
		`SELECT id, name, domain, owner_id, theme, created_at
		 FROM sites WHERE id = ?`, id,
	).Scan(&s.ID, &s.Name, &s.Domain, &s.OwnerID, &s.Theme, &s.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting site: %w", err)
	}
	return s, nil
}

func (db *DB) UserCanAccessSite(userID, siteID int64) (bool, error) {
	var count int
	err := db.QueryRowQ(`
		SELECT COUNT(*) FROM sites s
		WHERE s.id = ? AND (s.owner_id = ? OR EXISTS (
			SELECT 1 FROM site_users su WHERE su.site_id = s.id AND su.user_id = ?
		))`, siteID, userID, userID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("checking site access: %w", err)
	}
	return count > 0, nil
}

func (db *DB) GetSiteByDomain(domain string) (*models.Site, error) {
	s := &models.Site{}
	err := db.QueryRowQ(
		`SELECT id, name, domain, owner_id, theme, created_at
		 FROM sites WHERE domain = ?`, domain,
	).Scan(&s.ID, &s.Name, &s.Domain, &s.OwnerID, &s.Theme, &s.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting site by domain: %w", err)
	}
	return s, nil
}

func (db *DB) ListSites() ([]models.Site, error) {
	rows, err := db.QueryQ(
		`SELECT id, name, domain, owner_id, theme, created_at
		 FROM sites ORDER BY name`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing sites: %w", err)
	}
	defer rows.Close()

	var sites []models.Site
	for rows.Next() {
		var s models.Site
		if err := rows.Scan(&s.ID, &s.Name, &s.Domain, &s.OwnerID, &s.Theme, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning site: %w", err)
		}
		sites = append(sites, s)
	}
	return sites, rows.Err()
}

func (db *DB) UpdateSite(id int64, name, domain, theme string) error {
	_, err := db.ExecQ(
		`UPDATE sites SET name=?, domain=?, theme=? WHERE id=?`,
		name, domain, theme, id,
	)
	if err != nil {
		return fmt.Errorf("updating site: %w", err)
	}
	return nil
}

func (db *DB) DeleteSite(id int64) error {
	_, err := db.ExecQ("DELETE FROM sites WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting site: %w", err)
	}
	return nil
}

func (db *DB) EnsureDefaultSite(name string, ownerID int64) (*models.Site, error) {
	sites, err := db.ListSites()
	if err != nil {
		return nil, fmt.Errorf("ensuring default site: %w", err)
	}

	if len(sites) > 0 {
		return &sites[0], nil
	}

	return db.CreateSite(name, "", ownerID)
}

func (db *DB) ThemeInUse(name string) (bool, error) {
	var count int
	err := db.QueryRowQ(`SELECT COUNT(*) FROM sites WHERE theme = ?`, name).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("checking theme usage: %w", err)
	}
	return count > 0, nil
}
