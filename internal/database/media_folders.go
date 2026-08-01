package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreateMediaFolder(siteID int64, name string, parentID *int64) (*models.MediaFolder, error) {
	if parentID != nil {
		if _, err := db.GetMediaFolderForSite(siteID, *parentID); err != nil {
			return nil, fmt.Errorf("checking parent media folder: %w", err)
		}
	}
	f := &models.MediaFolder{}
	err := db.QueryRowQ(
		`INSERT INTO media_folders (site_id, name, parent_id)
		 VALUES (?, ?, ?)
		 RETURNING id, site_id, name, parent_id, created_at`,
		siteID, name, parentID,
	).Scan(&f.ID, &f.SiteID, &f.Name, &f.ParentID, &f.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating media folder: %w", err)
	}
	return f, nil
}

func (db *DB) GetMediaFolder(id int64) (*models.MediaFolder, error) {
	f := &models.MediaFolder{}
	err := db.QueryRowQ(
		`SELECT id, site_id, name, parent_id, created_at FROM media_folders WHERE id = ?`, id,
	).Scan(&f.ID, &f.SiteID, &f.Name, &f.ParentID, &f.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting media folder: %w", err)
	}
	return f, nil
}

func (db *DB) ListMediaFolders(siteID int64) ([]models.MediaFolder, error) {
	rows, err := db.QueryQ(
		`SELECT id, site_id, name, parent_id, created_at FROM media_folders WHERE site_id = ? ORDER BY name`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing media folders: %w", err)
	}
	defer rows.Close()

	var folders []models.MediaFolder
	for rows.Next() {
		var f models.MediaFolder
		if err := rows.Scan(&f.ID, &f.SiteID, &f.Name, &f.ParentID, &f.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning media folder: %w", err)
		}
		folders = append(folders, f)
	}
	return folders, rows.Err()
}

func (db *DB) UpdateMediaFolder(id int64, name string) error {
	_, err := db.ExecQ("UPDATE media_folders SET name = ? WHERE id = ?", name, id)
	if err != nil {
		return fmt.Errorf("updating media folder: %w", err)
	}
	return nil
}

func (db *DB) UpdateMediaFolderForSite(siteID, id int64, name string) error {
	_, err := db.ExecQ("UPDATE media_folders SET name = ? WHERE id = ? AND site_id = ?", name, id, siteID)
	if err != nil {
		return fmt.Errorf("updating site media folder: %w", err)
	}
	return nil
}

func (db *DB) DeleteMediaFolder(id int64) error {
	// Detach media from this folder
	if _, err := db.ExecQ("UPDATE media SET folder_id = NULL WHERE folder_id = ?", id); err != nil {
		return fmt.Errorf("detaching media from folder: %w", err)
	}
	// Reparent sub-folders to parent
	f, err := db.GetMediaFolder(id)
	if err != nil {
		return fmt.Errorf("getting media folder: %w", err)
	}
	if _, err := db.ExecQ("UPDATE media_folders SET parent_id = ? WHERE parent_id = ?", f.ParentID, id); err != nil {
		return fmt.Errorf("reparenting sub-folders: %w", err)
	}
	if _, err := db.ExecQ("DELETE FROM media_folders WHERE id = ?", id); err != nil {
		return fmt.Errorf("deleting media folder: %w", err)
	}
	return nil
}

func (db *DB) DeleteMediaFolderForSite(siteID, id int64) error {
	f, err := db.GetMediaFolderForSite(siteID, id)
	if err != nil {
		return fmt.Errorf("getting site media folder: %w", err)
	}
	if _, err := db.ExecQ("UPDATE media SET folder_id = NULL WHERE folder_id = ? AND site_id = ?", id, siteID); err != nil {
		return fmt.Errorf("detaching site media from folder: %w", err)
	}
	if _, err := db.ExecQ("UPDATE media_folders SET parent_id = ? WHERE parent_id = ? AND site_id = ?", f.ParentID, id, siteID); err != nil {
		return fmt.Errorf("reparenting site sub-folders: %w", err)
	}
	if _, err := db.ExecQ("DELETE FROM media_folders WHERE id = ? AND site_id = ?", id, siteID); err != nil {
		return fmt.Errorf("deleting site media folder: %w", err)
	}
	return nil
}

func (db *DB) GetMediaFolderForSite(siteID, id int64) (*models.MediaFolder, error) {
	f := &models.MediaFolder{}
	err := db.QueryRowQ("SELECT id, site_id, name, parent_id, created_at FROM media_folders WHERE id = ? AND site_id = ?", id, siteID).
		Scan(&f.ID, &f.SiteID, &f.Name, &f.ParentID, &f.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting site media folder: %w", err)
	}
	return f, nil
}
