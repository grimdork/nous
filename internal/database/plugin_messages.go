package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreatePluginMessage(msg *models.PluginMessage) (int64, error) {
	var id int64
	if db.Driver != "sqlite" {
		err := db.QueryRowQ(
			`INSERT INTO plugin_messages (site_id, plugin_id, page_id, from_name, from_email, subject, body, raw_data, sender_ip, recipient_user_id, status, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			msg.SiteID, msg.PluginID, msg.PageID, msg.FromName, msg.FromEmail,
			msg.Subject, msg.Body, msg.RawData, msg.SenderIP,
			msg.RecipientUserID, msg.Status, msg.CreatedAt,
		).Scan(&id)
		return id, err
	}

	res, err := db.ExecQ(
		`INSERT INTO plugin_messages (site_id, plugin_id, page_id, from_name, from_email, subject, body, raw_data, sender_ip, recipient_user_id, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		msg.SiteID, msg.PluginID, msg.PageID, msg.FromName, msg.FromEmail,
		msg.Subject, msg.Body, msg.RawData, msg.SenderIP,
		msg.RecipientUserID, msg.Status, msg.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (db *DB) ListPluginMessages(siteID int64, pluginID, status string, recipientUserID int64, offset, limit int) ([]models.PluginMessage, error) {
	where := "WHERE site_id = ?"
	args := []any{siteID}

	if pluginID != "" {
		where += " AND plugin_id = ?"
		args = append(args, pluginID)
	}
	if status != "" {
		where += " AND status = ?"
		args = append(args, status)
	}
	if recipientUserID > 0 {
		where += " AND recipient_user_id = ?"
		args = append(args, recipientUserID)
	}

	q := fmt.Sprintf(`SELECT id, site_id, plugin_id, page_id, from_name, from_email, subject, body, raw_data, sender_ip, recipient_user_id, status, created_at
		FROM plugin_messages %s ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	args = append(args, limit, offset)

	rows, err := db.QueryQ(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []models.PluginMessage
	for rows.Next() {
		var m models.PluginMessage
		if err := rows.Scan(&m.ID, &m.SiteID, &m.PluginID, &m.PageID,
			&m.FromName, &m.FromEmail, &m.Subject, &m.Body,
			&m.RawData, &m.SenderIP, &m.RecipientUserID, &m.Status, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

func (db *DB) GetPluginMessage(siteID, id int64) (*models.PluginMessage, error) {
	var m models.PluginMessage
	err := db.QueryRowQ(
		`SELECT id, site_id, plugin_id, page_id, from_name, from_email, subject, body, raw_data, sender_ip, recipient_user_id, status, created_at
		 FROM plugin_messages WHERE id = ? AND site_id = ?`, id, siteID,
	).Scan(&m.ID, &m.SiteID, &m.PluginID, &m.PageID,
		&m.FromName, &m.FromEmail, &m.Subject, &m.Body,
		&m.RawData, &m.SenderIP, &m.RecipientUserID, &m.Status, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (db *DB) UpdatePluginMessageStatus(siteID, id int64, status string) error {
	_, err := db.ExecQ(`UPDATE plugin_messages SET status = ? WHERE id = ? AND site_id = ?`, status, id, siteID)
	return err
}

func (db *DB) DeletePluginMessage(siteID, id int64) error {
	_, err := db.ExecQ(`DELETE FROM plugin_messages WHERE id = ? AND site_id = ?`, id, siteID)
	return err
}
