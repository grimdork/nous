package database

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

type migrationFile struct {
	Version  int
	Postgres string
	SQLite   string
}

func (db *DB) RunMigrations() error {
	_, err := db.Exec("CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT)")
	if err != nil {
		return fmt.Errorf("creating schema_migrations table: %w", err)
	}

	files, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("reading migrations directory: %w", err)
	}

	// Group files by version number
	type pair struct {
		postgres string
		sqlite   string
	}
	groups := make(map[int]*pair)
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := f.Name()
		ext := filepath.Ext(name)
		if ext != ".sql" {
			continue
		}
		parts := strings.SplitN(name, "_", 2)
		version, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		suffix := strings.TrimSuffix(parts[1], ".sql")
		if _, ok := groups[version]; !ok {
			groups[version] = &pair{}
		}
		data, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("reading migration %s: %w", name, err)
		}
		switch suffix {
		case "postgres":
			groups[version].postgres = string(data)
		case "sqlite":
			groups[version].sqlite = string(data)
		}
	}

	var versions []int
	for v := range groups {
		versions = append(versions, v)
	}
	sort.Ints(versions)

	for _, v := range versions {
		if err := db.runMigration(v, groups[v].postgres, groups[v].sqlite); err != nil {
			return fmt.Errorf("migration %d: %w", v, err)
		}
	}
	return nil
}

func (db *DB) runMigration(version int, pgSQL, sqliteSQL string) error {
	var count int
	err := db.QueryRowQ("SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	sql := pgSQL
	if db.Driver == "sqlite" {
		sql = sqliteSQL
	}

	statements := strings.Split(sql, ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		var execErr error
		if db.Driver == "sqlite" {
			_, execErr = db.Exec(stmt)
		} else {
			_, execErr = db.Exec(stmt)
		}
		if execErr != nil && db.Driver == "sqlite" &&
			(strings.Contains(execErr.Error(), "duplicate column") ||
				strings.Contains(execErr.Error(), "no such column") ||
				os.IsNotExist(execErr)) {
			continue
		}
		if execErr != nil {
			return fmt.Errorf("executing migration statement: %w", execErr)
		}
	}

	_, err = db.ExecQ("INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)", version, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("recording migration: %w", err)
	}

	return nil
}
