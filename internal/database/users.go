package database

import (
	"fmt"

	"github.com/grimdork/nous/internal/models"
)

func (db *DB) CreateUser(email, passwordHash, displayName, role string) (*models.User, error) {
	u := &models.User{}
	err := db.QueryRowQ(
		`INSERT INTO users (email, password_hash, display_name, role)
		 VALUES (?, ?, ?, ?)
		 RETURNING id, email, display_name, role, created_at, updated_at`,
		email, passwordHash, displayName, role,
	).Scan(&u.ID, &u.Email, &u.DisplayName, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}
	u.PasswordHash = passwordHash
	return u, nil
}

func (db *DB) GetUserByID(id int64) (*models.User, error) {
	u := &models.User{}
	err := db.QueryRowQ(
		`SELECT id, email, password_hash, display_name, role, created_at, updated_at
		 FROM users WHERE id = ?`, id,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting user by id: %w", err)
	}
	return u, nil
}

func (db *DB) GetUserByEmail(email string) (*models.User, error) {
	u := &models.User{}
	err := db.QueryRowQ(
		`SELECT id, email, password_hash, display_name, role, created_at, updated_at
		 FROM users WHERE email = ?`, email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting user by email: %w", err)
	}
	return u, nil
}

func (db *DB) ListUsers() ([]models.User, error) {
	rows, err := db.QueryQ(
		`SELECT id, email, password_hash, display_name, role, created_at, updated_at
		 FROM users ORDER BY email`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing users: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Role, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning user: %w", err)
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (db *DB) UpdateUser(u *models.User) error {
	_, err := db.ExecQ(
		"UPDATE users SET email = ?, display_name = ?, role = ?, updated_at = ? WHERE id = ?",
		u.Email, u.DisplayName, u.Role, models.TimestampNow(), u.ID,
	)
	if err != nil {
		return fmt.Errorf("updating user: %w", err)
	}
	return nil
}

func (db *DB) UpdateUserPassword(id int64, hash string) error {
	_, err := db.ExecQ("UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?", hash, models.TimestampNow(), id)
	if err != nil {
		return fmt.Errorf("updating user password: %w", err)
	}
	return nil
}

func (db *DB) UpdateUserRole(id int64, role string) error {
	_, err := db.ExecQ("UPDATE users SET role = ?, updated_at = ? WHERE id = ?", role, models.TimestampNow(), id)
	if err != nil {
		return fmt.Errorf("updating user role: %w", err)
	}
	return nil
}

func (db *DB) DeleteUser(id int64) error {
	_, err := db.ExecQ("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting user: %w", err)
	}
	return nil
}

func (db *DB) EnsurePersonalProfile(siteID, userID int64, displayName string) (*models.AttributionProfile, error) {
	slug := fmt.Sprintf("profile-%d", userID)
	existing, err := db.ListProfiles(siteID)
	if err == nil {
		for _, p := range existing {
			if p.Slug == slug {
				if p.Name != displayName {
					if err := db.UpdateProfile(p.ID, displayName, slug); err != nil {
						return nil, err
					}
					p.Name = displayName
				}
				return &p, nil
			}
		}
	}

	p, err := db.CreateProfile(siteID, displayName, slug, "personal")
	if err != nil {
		return nil, err
	}

	if err := db.SetProfileMembers(p.ID, []int64{userID}); err != nil {
		return nil, err
	}

	return p, nil
}

func (db *DB) EnsureContributorFolder(siteID, userID int64, folderName string) (*models.MediaFolder, error) {
	folders, err := db.ListMediaFolders(siteID)
	if err == nil {
		for _, f := range folders {
			if f.Name == folderName {
				return &f, nil
			}
		}
	}

	return db.CreateMediaFolder(siteID, folderName, nil)
}
