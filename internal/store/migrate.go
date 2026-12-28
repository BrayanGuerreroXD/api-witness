package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// ErrNewerSchema means the database was written by a newer ApiWitness.
var ErrNewerSchema = errors.New("database is from a newer version of ApiWitness; update ApiWitness to open it")

type migration struct {
	version int
	name    string
	script  string
}

// embeddedMigrations returns the shipped migrations in order. Their names are
// NNNN_description.sql, numbered from 1 without gaps.
func embeddedMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("list migrations: %w", err)
	}
	var migrations []migration
	for i, entry := range entries {
		number, _, _ := strings.Cut(entry.Name(), "_")
		if version, err := strconv.Atoi(number); err != nil || version != i+1 {
			return nil, fmt.Errorf("migration %s is out of order", entry.Name())
		}
		script, err := migrationFiles.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}
		migrations = append(migrations, migration{version: i + 1, name: entry.Name(), script: string(script)})
	}
	return migrations, nil
}

func latestVersion(migrations []migration) int {
	if len(migrations) == 0 {
		return 0
	}
	return migrations[len(migrations)-1].version
}

type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// schemaVersion returns the last applied migration, or 0 when none is recorded.
func schemaVersion(ctx context.Context, db querier) (int, error) {
	var tables int
	const find = `SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'schema_migrations'`
	if err := db.QueryRowContext(ctx, find).Scan(&tables); err != nil {
		return 0, fmt.Errorf("read schema: %w", err)
	}
	if tables == 0 {
		return 0, nil
	}
	var version int
	if err := db.QueryRowContext(ctx, `SELECT coalesce(max(version), 0) FROM schema_migrations`).Scan(&version); err != nil {
		return 0, fmt.Errorf("read schema version: %w", err)
	}
	return version, nil
}

// checkVersion looks at an existing database through a read-only connection, so
// that a newer one is refused without any change to its file. It reports
// whether the database already holds tables.
func checkVersion(ctx context.Context, path string, latest int) (existing bool, err error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && info.Size() == 0) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect database: %w", err)
	}
	handle, err := sql.Open("sqlite", dataSource(path, "mode=ro", "_pragma=busy_timeout(5000)"))
	if err != nil {
		return false, fmt.Errorf("inspect database: %w", err)
	}
	defer func() { err = errors.Join(err, handle.Close()) }()

	var version, tables int
	err = retryBusy(ctx, func() (err error) {
		if version, err = schemaVersion(ctx, handle); err != nil {
			return err
		}
		return handle.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type = 'table'`).Scan(&tables)
	})
	if err != nil {
		return false, fmt.Errorf("inspect database: %w", err)
	}
	if version > latest {
		return false, fmt.Errorf("schema version %d, supported %d: %w", version, latest, ErrNewerSchema)
	}
	return tables > 0, nil
}

// migrate applies the pending migrations in one transaction, after copying a
// database that already held data.
func migrate(ctx context.Context, handle *sql.DB, path string, existing bool, migrations []migration) error {
	var version int
	err := retryBusy(ctx, func() (err error) {
		version, err = schemaVersion(ctx, handle)
		return err
	})
	if err != nil {
		return err
	}
	latest := latestVersion(migrations)
	if version == latest {
		return nil
	}

	var backup string
	if existing && version < latest {
		backup = fmt.Sprintf("%s.v%d-%d-%d.bak", path, version, time.Now().UnixNano(), os.Getpid())
		if err := retryBusy(ctx, func() error {
			_, err := handle.ExecContext(ctx, `VACUUM INTO ?`, backup)
			return err
		}); err != nil {
			return fmt.Errorf("back up database: %w", err)
		}
	}

	err = withTx(ctx, handle, func(tx *sql.Tx) error {
		// Another process may have migrated since the version was read.
		current, err := schemaVersion(ctx, tx)
		if err != nil {
			return err
		}
		if current > latest {
			return fmt.Errorf("schema version %d, supported %d: %w", current, latest, ErrNewerSchema)
		}
		if backup != "" && current != version {
			// The copy may already hold the newer schema.
			if err := os.Remove(backup); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("remove stale backup: %w", err)
			}
		}
		return apply(ctx, tx, current, migrations)
	})
	if err == nil && backup != "" {
		// Only the latest copy is kept. One that cannot be deleted now is
		// deleted after a later migration, and does not fail this one.
		_ = removeBackups(path, 1)
	}
	return err
}

func apply(ctx context.Context, tx *sql.Tx, current int, migrations []migration) error {
	const create = `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY, name TEXT NOT NULL, applied_at TEXT NOT NULL)`
	if _, err := tx.ExecContext(ctx, create); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	first := slices.IndexFunc(migrations, func(m migration) bool { return m.version > current })
	if first < 0 {
		return nil
	}
	for _, m := range migrations[first:] {
		if _, err := tx.ExecContext(ctx, m.script); err != nil {
			return fmt.Errorf("apply migration %s: %w", m.name, err)
		}
		const record = `INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)`
		if _, err := tx.ExecContext(ctx, record, m.version, m.name, time.Now().UTC().Format(time.RFC3339)); err != nil {
			return fmt.Errorf("record migration %s: %w", m.name, err)
		}
	}
	return nil
}
