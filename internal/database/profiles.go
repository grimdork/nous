package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreateProfile(siteID int64, name, slug, profileType string) (*models.AttributionProfile, error) {
	p := &models.AttributionProfile{}
	err := db.QueryRowQ(
		`INSERT INTO attribution_profiles (site_id, name, slug, type)
		 VALUES (?, ?, ?, ?)
		 RETURNING id, site_id, name, slug, type, created_at`,
		siteID, name, slug, profileType,
	).Scan(&p.ID, &p.SiteID, &p.Name, &p.Slug, &p.Type, &p.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating profile: %w", err)
	}
	return p, nil
}

func (db *DB) GetProfile(id int64) (*models.AttributionProfile, error) {
	p := &models.AttributionProfile{}
	err := db.QueryRowQ(
		`SELECT id, site_id, name, slug, type, created_at FROM attribution_profiles WHERE id = ?`, id,
	).Scan(&p.ID, &p.SiteID, &p.Name, &p.Slug, &p.Type, &p.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting profile: %w", err)
	}
	return p, nil
}

func (db *DB) GetProfileForSite(siteID, id int64) (*models.AttributionProfile, error) {
	p := &models.AttributionProfile{}
	err := db.QueryRowQ(
		`SELECT id, site_id, name, slug, type, created_at FROM attribution_profiles WHERE id = ? AND site_id = ?`, id, siteID,
	).Scan(&p.ID, &p.SiteID, &p.Name, &p.Slug, &p.Type, &p.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting site profile: %w", err)
	}
	return p, nil
}

func (db *DB) ListProfiles(siteID int64) ([]models.AttributionProfile, error) {
	rows, err := db.QueryQ(
		`SELECT id, site_id, name, slug, type, created_at FROM attribution_profiles WHERE site_id = ? ORDER BY type, name`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing profiles: %w", err)
	}
	defer rows.Close()

	var items []models.AttributionProfile
	for rows.Next() {
		var p models.AttributionProfile
		if err := rows.Scan(&p.ID, &p.SiteID, &p.Name, &p.Slug, &p.Type, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning profile: %w", err)
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (db *DB) UpdateProfile(id int64, name, slug string) error {
	_, err := db.ExecQ("UPDATE attribution_profiles SET name = ?, slug = ? WHERE id = ?", name, slug, id)
	if err != nil {
		return fmt.Errorf("updating profile: %w", err)
	}
	return nil
}

func (db *DB) UpdateProfileForSite(siteID, id int64, name, slug string) error {
	_, err := db.ExecQ("UPDATE attribution_profiles SET name = ?, slug = ? WHERE id = ? AND site_id = ?", name, slug, id, siteID)
	if err != nil {
		return fmt.Errorf("updating site profile: %w", err)
	}
	return nil
}

func (db *DB) DeleteProfile(id int64) error {
	_, err := db.ExecQ("DELETE FROM attribution_profiles WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting profile: %w", err)
	}
	return nil
}

func (db *DB) DeleteProfileForSite(siteID, id int64) error {
	_, err := db.ExecQ("DELETE FROM attribution_profiles WHERE id = ? AND site_id = ?", id, siteID)
	if err != nil {
		return fmt.Errorf("deleting site profile: %w", err)
	}
	return nil
}

func (db *DB) SetProfileMembers(profileID int64, userIDs []int64) error {
	_, err := db.ExecQ("DELETE FROM profile_members WHERE profile_id = ?", profileID)
	if err != nil {
		return fmt.Errorf("clearing profile members: %w", err)
	}
	for _, uid := range userIDs {
		_, err := db.ExecQ("INSERT INTO profile_members (profile_id, user_id) VALUES (?, ?)", profileID, uid)
		if err != nil {
			return fmt.Errorf("adding profile member: %w", err)
		}
	}
	return nil
}

func (db *DB) GetProfileMembers(profileID int64) ([]models.ProfileMember, error) {
	rows, err := db.QueryQ(
		`SELECT profile_id, user_id FROM profile_members WHERE profile_id = ?`, profileID,
	)
	if err != nil {
		return nil, fmt.Errorf("getting profile members: %w", err)
	}
	defer rows.Close()

	var items []models.ProfileMember
	for rows.Next() {
		var m models.ProfileMember
		if err := rows.Scan(&m.ProfileID, &m.UserID); err != nil {
			return nil, fmt.Errorf("scanning profile member: %w", err)
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (db *DB) ListUserProfiles(siteID, userID int64) ([]models.AttributionProfile, error) {
	rows, err := db.QueryQ(
		`SELECT ap.id, ap.site_id, ap.name, ap.slug, ap.type, ap.created_at
		 FROM attribution_profiles ap
		 LEFT JOIN profile_members pm ON pm.profile_id = ap.id
		 WHERE ap.site_id = ? AND ((ap.type = 'personal' AND ap.slug = 'profile-' || ?) OR pm.user_id = ?)
		 ORDER BY ap.type, ap.name`,
		siteID, userID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing user profiles: %w", err)
	}
	defer rows.Close()

	var items []models.AttributionProfile
	for rows.Next() {
		var p models.AttributionProfile
		if err := rows.Scan(&p.ID, &p.SiteID, &p.Name, &p.Slug, &p.Type, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning user profile: %w", err)
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (db *DB) GetUserMediaUsage(siteID, userID int64) (int64, error) {
	var total int64
	err := db.QueryRowQ(
		`SELECT COALESCE(SUM(size_bytes), 0) FROM media WHERE site_id = ? AND uploaded_by = ?`,
		siteID, userID,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("getting media usage: %w", err)
	}
	return total, nil
}
