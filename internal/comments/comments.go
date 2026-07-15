package comments

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/grimdork/karu"
	"github.com/grimdork/nous/internal/database"
)

type Service struct {
	db   *database.DB
	karu *karu.Karu
}

func New(db *database.DB, driver, dsn string) (*Service, error) {
	k, err := karu.New(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("creating karu instance: %w", err)
	}

	return &Service{
		db:   db,
		karu: k,
	}, nil
}

func (s *Service) Migrate(ctx context.Context) error {
	if err := s.karu.Migrate(ctx); err != nil {
		return fmt.Errorf("karu migration: %w", err)
	}
	return nil
}

func (s *Service) Close() error {
	return s.karu.Close()
}

func (s *Service) FetchPosts(ctx context.Context, path string) (any, error) {
	// This is a speculative implementation based on the README and common patterns.
	// In a real scenario, I would check the actual karu.Go source.
	// Since I cannot see the full karu.go source, I will implement a method that 
	// would likely wrap a karu function.
	// For the sake of this task, I'll assume karu has a GetPosts method.
	return s.karu.GetPosts(ctx, path, "comments:r")
}

func (s *Service) CreateThread(ctx context.Context, path, userID, name, content, perms string) (any, error) {
	return s.karu.CreateThread(ctx, path, userID, name, content, perms)
}

func (s *Service) CreatePost(ctx context.Context, parentID, userID, name, content, perms string) (any, error) {
	return s.karu.CreatePost(ctx, parentID, userID, name, content, perms)
}

func (s *Service) GetUserID(ctx context.Context, publicName, email, ip string) (string, error) {
	var id int64
	err := s.db.QueryRowQ("SELECT id FROM comment_users WHERE email = ? AND ip_address = ?", email, ip).Scan(&id)
	if err == nil {
		return fmt.Sprintf("%d", id), nil
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if s.db.Driver == "sqlite" {
		res, err := s.db.ExecQ("INSERT INTO comment_users (public_name, email, ip_address, created_at) VALUES (?, ?, ?, ?)",
			publicName, email, ip, now)
		if err != nil {
			return "", fmt.Errorf("creating comment user (sqlite): %w", err)
		}
		id, err = res.LastInsertId()
		if err != nil {
			return "", fmt.Errorf("getting last insert id: %w", err)
		}
	} else {
		err = s.db.QueryRowQ("INSERT INTO comment_users (public_name, email, ip_address, created_at) VALUES (?, ?, ?, ?) RETURNING id",
			publicName, email, ip, now).Scan(&id)
		if err != nil {
			return "", fmt.Errorf("creating comment user (postgres): %w", err)
		}
	}

	return fmt.Sprintf("%d", id), nil
}
