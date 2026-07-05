package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/grimdork/nous/internal/models"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
	Driver string
}

func Open(dsn string) (*DB, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return nil, fmt.Errorf("db: DSN is required")
	}

	driver, connStr := detectDriver(dsn)
	if driver == "sqlite" {
		dir := filepath.Dir(rawSQLitePath(connStr))
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, fmt.Errorf("db: creating data directory: %w", err)
			}
		}
	}

	conn, err := sql.Open(driver, connStr)
	if err != nil {
		return nil, fmt.Errorf("db: opening %s connection: %w", driver, err)
	}

	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(5)

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("db: pinging %s: %w", driver, err)
	}

	return &DB{DB: conn, Driver: driver}, nil
}

func (db *DB) BuildQuery(query string) string {
	return BuildQuery(db.Driver, query)
}

func (db *DB) toDriverArgs(args []any) []any {
	out := make([]any, len(args))
	for i, a := range args {
		switch v := a.(type) {
		case time.Time:
			if db.Driver == "sqlite" {
				out[i] = v.UTC().Format("2006-01-02T15:04:05Z")
			} else {
				out[i] = v
			}
		case models.Timestamp:
			if db.Driver == "sqlite" {
				if v.IsZero() {
					out[i] = nil
				} else {
					out[i] = v.UTC().Format("2006-01-02T15:04:05Z")
				}
			} else {
				out[i] = v.Time
			}
		case *models.Timestamp:
			if v == nil {
				out[i] = nil
			} else if db.Driver == "sqlite" {
				if v.IsZero() {
					out[i] = nil
				} else {
					out[i] = v.UTC().Format("2006-01-02T15:04:05Z")
				}
			} else {
				out[i] = v.Time
			}
		default:
			out[i] = a
		}
	}
	return out
}

func (db *DB) ExecQ(query string, args ...any) (sql.Result, error) {
	return db.Exec(db.BuildQuery(query), db.toDriverArgs(args)...)
}

func (db *DB) QueryQ(query string, args ...any) (*sql.Rows, error) {
	return db.Query(db.BuildQuery(query), db.toDriverArgs(args)...)
}

func (db *DB) QueryRowQ(query string, args ...any) *sql.Row {
	return db.QueryRow(db.BuildQuery(query), db.toDriverArgs(args)...)
}

func (db *DB) PrepareQ(query string) (*sql.Stmt, error) {
	return db.Prepare(db.BuildQuery(query))
}

func (db *DB) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func detectDriver(dsn string) (string, string) {
	lower := strings.ToLower(dsn)
	if strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://") {
		return "pgx", dsn
	}

	if strings.HasPrefix(lower, "file:") {
		return "sqlite", dsn
	}

	if strings.HasPrefix(lower, "sqlite://") {
		return "sqlite", dsn[9:]
	}

	return "sqlite", dsn
}

func rawSQLitePath(dsn string) string {
	before, _, _ := strings.Cut(dsn, "?")
	before = strings.TrimPrefix(before, "file:")
	return before
}
