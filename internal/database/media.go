package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

type ReplaceMediaResult struct {
	OldPath string
}

func (db *DB) ReplaceMedia(ctx context.Context, replaceID int64, med *models.Media) (*ReplaceMediaResult, error) {
	var result ReplaceMediaResult
	err := db.WithTx(ctx, func(tx *sql.Tx) error {
		var oldPath, oldFilename string
		var oldSizeBytes int64
		var oldUploadedBy int64
		err := tx.QueryRow(db.BuildQuery(
			`SELECT path, filename, size_bytes, uploaded_by FROM media WHERE id = ?`,
		), db.toDriverArgs([]any{replaceID})...).Scan(&oldPath, &oldFilename, &oldSizeBytes, &oldUploadedBy)
		if err != nil {
			return err
		}
		result.OldPath = oldPath

		var versionCount int
		tx.QueryRow(db.BuildQuery(
			`SELECT COUNT(*) FROM media_versions WHERE media_id = ?`,
		), db.toDriverArgs([]any{replaceID})...).Scan(&versionCount)
		versionCount++

		_, err = tx.Exec(db.BuildQuery(
			`INSERT INTO media_versions (media_id, version, filename, path, size_bytes, uploaded_by)
			 VALUES (?, ?, ?, ?, ?, ?)`,
		), db.toDriverArgs([]any{replaceID, versionCount, oldFilename, oldPath, oldSizeBytes, oldUploadedBy})...)
		if err != nil {
			return fmt.Errorf("creating media version: %w", err)
		}

		_, err = tx.Exec(db.BuildQuery(
			`UPDATE media SET filename=?, original_name=?, path=?, mime_type=?, size_bytes=?, width=?, height=?, thumbnail_path=?, alt_text=?, description=?, folder_id=?
			 WHERE id=?`,
		), db.toDriverArgs([]any{med.Filename, med.OriginalName, med.Path, med.MimeType, med.SizeBytes,
			med.Width, med.Height, med.ThumbnailPath, med.AltText, med.Description, med.FolderID, replaceID})...)
		if err != nil {
			return fmt.Errorf("updating media: %w", err)
		}

		med.ID = replaceID
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (db *DB) CreateMedia(m *models.Media) (*models.Media, error) {
	if m.FolderID != nil {
		var count int
		if err := db.QueryRowQ("SELECT COUNT(*) FROM media_folders WHERE id = ? AND site_id = ?", *m.FolderID, m.SiteID).Scan(&count); err != nil {
			return nil, fmt.Errorf("checking media folder: %w", err)
		}
		if count == 0 {
			return nil, fmt.Errorf("media folder not found")
		}
	}
	created := &models.Media{}
	err := db.QueryRowQ(
		`INSERT INTO media (site_id, folder_id, filename, original_name, path, mime_type, size_bytes, width, height, thumbnail_path, alt_text, description, uploaded_by)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 RETURNING id, site_id, folder_id, filename, original_name, path, mime_type, size_bytes, width, height, thumbnail_path, alt_text, description, uploaded_by, created_at`,
		m.SiteID, m.FolderID, m.Filename, m.OriginalName, m.Path, m.MimeType, m.SizeBytes, m.Width, m.Height,
		m.ThumbnailPath, m.AltText, m.Description, m.UploadedBy,
	).Scan(&created.ID, &created.SiteID, &created.FolderID, &created.Filename, &created.OriginalName, &created.Path,
		&created.MimeType, &created.SizeBytes, &created.Width, &created.Height,
		&created.ThumbnailPath, &created.AltText, &created.Description, &created.UploadedBy, &created.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating media: %w", err)
	}
	return created, nil
}

func (db *DB) GetMedia(id int64) (*models.Media, error) {
	m := &models.Media{}
	err := db.QueryRowQ(
		`SELECT id, site_id, folder_id, filename, original_name, path, mime_type, size_bytes, width, height, thumbnail_path, alt_text, description, uploaded_by, created_at
		 FROM media WHERE id = ?`, id,
	).Scan(&m.ID, &m.SiteID, &m.FolderID, &m.Filename, &m.OriginalName, &m.Path,
		&m.MimeType, &m.SizeBytes, &m.Width, &m.Height,
		&m.ThumbnailPath, &m.AltText, &m.Description, &m.UploadedBy, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting media: %w", err)
	}
	return m, nil
}

func (db *DB) GetMediaForSite(siteID, id int64) (*models.Media, error) {
	m := &models.Media{}
	err := db.QueryRowQ(
		`SELECT id, site_id, folder_id, filename, original_name, path, mime_type, size_bytes, width, height, thumbnail_path, alt_text, description, uploaded_by, created_at
		 FROM media WHERE id = ? AND site_id = ?`, id, siteID,
	).Scan(&m.ID, &m.SiteID, &m.FolderID, &m.Filename, &m.OriginalName, &m.Path,
		&m.MimeType, &m.SizeBytes, &m.Width, &m.Height, &m.ThumbnailPath,
		&m.AltText, &m.Description, &m.UploadedBy, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting site media: %w", err)
	}
	return m, nil
}

func (db *DB) ListMedia(siteID int64, folderID *int64, offset, limit int) ([]models.Media, error) {
	if limit <= 0 {
		limit = 50
	}
	var rowsq string
	var args []any
	if folderID != nil {
		rowsq = `SELECT id, site_id, folder_id, filename, original_name, path, mime_type, size_bytes, width, height, thumbnail_path, alt_text, description, uploaded_by, created_at
		 FROM media WHERE site_id = ? AND folder_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`
		args = []any{siteID, *folderID, limit, offset}
	} else {
		rowsq = `SELECT id, site_id, folder_id, filename, original_name, path, mime_type, size_bytes, width, height, thumbnail_path, alt_text, description, uploaded_by, created_at
		 FROM media WHERE site_id = ? AND folder_id IS NULL ORDER BY created_at DESC LIMIT ? OFFSET ?`
		args = []any{siteID, limit, offset}
	}
	rows, err := db.QueryQ(rowsq, args...)
	if err != nil {
		return nil, fmt.Errorf("listing media: %w", err)
	}
	defer rows.Close()

	var items []models.Media
	for rows.Next() {
		var m models.Media
		if err := rows.Scan(&m.ID, &m.SiteID, &m.FolderID, &m.Filename, &m.OriginalName, &m.Path,
			&m.MimeType, &m.SizeBytes, &m.Width, &m.Height,
			&m.ThumbnailPath, &m.AltText, &m.Description, &m.UploadedBy, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning media: %w", err)
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (db *DB) ListMediaByIDs(ids []int64) ([]models.Media, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	q := `SELECT id, site_id, folder_id, filename, original_name, path, mime_type, size_bytes, width, height, thumbnail_path, alt_text, description, uploaded_by, created_at
		 FROM media WHERE id IN (`
	args := make([]any, len(ids))
	for i, id := range ids {
		if i > 0 {
			q += ", "
		}
		q += "?"
		args[i] = id
	}
	q += `)`
	rows, err := db.QueryQ(q, args...)
	if err != nil {
		return nil, fmt.Errorf("listing media by IDs: %w", err)
	}
	defer rows.Close()

	var items []models.Media
	for rows.Next() {
		var m models.Media
		if err := rows.Scan(&m.ID, &m.SiteID, &m.FolderID, &m.Filename, &m.OriginalName, &m.Path,
			&m.MimeType, &m.SizeBytes, &m.Width, &m.Height,
			&m.ThumbnailPath, &m.AltText, &m.Description, &m.UploadedBy, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning media: %w", err)
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (db *DB) UpdateMedia(m *models.Media) error {
	_, err := db.ExecQ(
		`UPDATE media SET filename=?, original_name=?, path=?, mime_type=?, size_bytes=?, width=?, height=?, thumbnail_path=?, alt_text=?, description=?, folder_id=?
		 WHERE id=?`,
		m.Filename, m.OriginalName, m.Path, m.MimeType, m.SizeBytes, m.Width, m.Height,
		m.ThumbnailPath, m.AltText, m.Description, m.FolderID, m.ID,
	)
	if err != nil {
		return fmt.Errorf("updating media: %w", err)
	}
	return nil
}

func (db *DB) UpdateMediaForSite(siteID int64, m *models.Media) error {
	if m.FolderID != nil {
		var count int
		if err := db.QueryRowQ("SELECT COUNT(*) FROM media_folders WHERE id = ? AND site_id = ?", *m.FolderID, siteID).Scan(&count); err != nil {
			return fmt.Errorf("checking media folder: %w", err)
		}
		if count == 0 {
			return fmt.Errorf("media folder not found")
		}
	}
	_, err := db.ExecQ(
		`UPDATE media SET filename=?, original_name=?, path=?, mime_type=?, size_bytes=?, width=?, height=?, thumbnail_path=?, alt_text=?, description=?, folder_id=?
		 WHERE id=? AND site_id=?`,
		m.Filename, m.OriginalName, m.Path, m.MimeType, m.SizeBytes, m.Width, m.Height,
		m.ThumbnailPath, m.AltText, m.Description, m.FolderID, m.ID, siteID,
	)
	if err != nil {
		return fmt.Errorf("updating site media: %w", err)
	}
	return nil
}

func (db *DB) DeleteMedia(id int64) error {
	if _, err := db.ExecQ("DELETE FROM media_versions WHERE media_id = ?", id); err != nil {
		return fmt.Errorf("deleting media versions: %w", err)
	}
	_, err := db.ExecQ("DELETE FROM media WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting media: %w", err)
	}
	return nil
}

func (db *DB) DeleteMediaForSite(siteID, id int64) error {
	if _, err := db.ExecQ("DELETE FROM media_versions WHERE media_id = ? AND media_id IN (SELECT id FROM media WHERE id = ? AND site_id = ?)", id, id, siteID); err != nil {
		return fmt.Errorf("deleting site media versions: %w", err)
	}
	if _, err := db.ExecQ("DELETE FROM media WHERE id = ? AND site_id = ?", id, siteID); err != nil {
		return fmt.Errorf("deleting site media: %w", err)
	}
	return nil
}

func (db *DB) CreateMediaVersion(mv *models.MediaVersion) (*models.MediaVersion, error) {
	created := &models.MediaVersion{}
	err := db.QueryRowQ(
		`INSERT INTO media_versions (media_id, version, filename, path, size_bytes, uploaded_by)
		 VALUES (?, ?, ?, ?, ?, ?)
		 RETURNING id, media_id, version, filename, path, size_bytes, uploaded_by, created_at`,
		mv.MediaID, mv.Version, mv.Filename, mv.Path, mv.SizeBytes, mv.UploadedBy,
	).Scan(&created.ID, &created.MediaID, &created.Version, &created.Filename, &created.Path,
		&created.SizeBytes, &created.UploadedBy, &created.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating media version: %w", err)
	}
	return created, nil
}

func (db *DB) ListMediaVersions(mediaID int64) ([]models.MediaVersion, error) {
	rows, err := db.QueryQ(
		`SELECT id, media_id, version, filename, path, size_bytes, uploaded_by, created_at
		 FROM media_versions WHERE media_id = ? ORDER BY version DESC`, mediaID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing media versions: %w", err)
	}
	defer rows.Close()

	var versions []models.MediaVersion
	for rows.Next() {
		var mv models.MediaVersion
		if err := rows.Scan(&mv.ID, &mv.MediaID, &mv.Version, &mv.Filename, &mv.Path,
			&mv.SizeBytes, &mv.UploadedBy, &mv.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning media version: %w", err)
		}
		versions = append(versions, mv)
	}
	return versions, rows.Err()
}

func (db *DB) ListMediaMissingThumbnails(siteID int64) ([]models.Media, error) {
	rows, err := db.QueryQ(
		`SELECT id, site_id, folder_id, filename, original_name, path, mime_type, size_bytes, width, height, thumbnail_path, alt_text, description, uploaded_by, created_at
		 FROM media WHERE site_id = ? AND mime_type LIKE 'image/%' AND (thumbnail_path IS NULL OR thumbnail_path = '')
		 ORDER BY created_at DESC`, siteID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing media missing thumbnails: %w", err)
	}
	defer rows.Close()

	var items []models.Media
	for rows.Next() {
		var m models.Media
		if err := rows.Scan(&m.ID, &m.SiteID, &m.FolderID, &m.Filename, &m.OriginalName, &m.Path,
			&m.MimeType, &m.SizeBytes, &m.Width, &m.Height,
			&m.ThumbnailPath, &m.AltText, &m.Description, &m.UploadedBy, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning media: %w", err)
		}
		items = append(items, m)
	}
	return items, rows.Err()
}
