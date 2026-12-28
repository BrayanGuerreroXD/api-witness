// Package store keeps a project's index, facts, runs and approvals in SQLite.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// busyWait bounds the retries made on top of SQLite's own busy timeout.
const busyWait = 30 * time.Second

// DB is one project database. Several processes may open the same file.
type DB struct {
	sql  *sql.DB
	path string
}

// Open opens or creates the database at path and brings its schema up to date.
// A database written by a newer version is refused and left unchanged.
func Open(ctx context.Context, path string) (*DB, error) {
	migrations, err := embeddedMigrations()
	if err != nil {
		return nil, err
	}
	return open(ctx, path, migrations)
}

func open(ctx context.Context, path string, migrations []migration) (*DB, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve database path: %w", err)
	}
	existing, err := checkVersion(ctx, path, latestVersion(migrations))
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create database folder: %w", err)
	}

	handle, err := sql.Open("sqlite", dataSource(path,
		"_txlock=immediate",
		"_pragma=busy_timeout(5000)",
		"_pragma=journal_mode(WAL)",
		"_pragma=foreign_keys(1)",
		// Deleted rows are overwritten, not only unlinked.
		"_pragma=secure_delete(1)",
	))
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	// Changing the journal mode can report busy without waiting.
	err = retryBusy(ctx, func() error { return handle.PingContext(ctx) })
	if err == nil {
		err = migrate(ctx, handle, path, existing, migrations)
	}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open database %s: %w", path, err), handle.Close())
	}
	return &DB{sql: handle, path: path}, nil
}

// SQL returns the handle for reads. Writes go through WithTx.
func (db *DB) SQL() *sql.DB { return db.sql }

// Close closes the database.
func (db *DB) Close() error {
	if err := db.sql.Close(); err != nil {
		return fmt.Errorf("close database: %w", err)
	}
	return nil
}

// WithTx runs fn in a write transaction, which is committed when fn returns nil
// and rolled back otherwise. The write lock is taken at the start, so fn never
// fails halfway because another writer got in. fn must not call WithTx.
func (db *DB) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	return withTx(ctx, db.sql, fn)
}

func withTx(ctx context.Context, handle *sql.DB, fn func(*sql.Tx) error) error {
	var tx *sql.Tx
	err := retryBusy(ctx, func() (err error) {
		tx, err = handle.BeginTx(ctx, nil)
		return err
	})
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	// Rollback does nothing once the transaction is committed.
	defer func() { _ = tx.Rollback() }()

	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// dataSource builds a file URI, so that no character of the path is read as an
// option.
func dataSource(path string, options ...string) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	uri := url.URL{Scheme: "file", Path: path}
	return uri.String() + "?" + strings.Join(options, "&")
}

// retryBusy repeats an operation that failed only because the database was in
// use. It must be safe to repeat.
func retryBusy(ctx context.Context, operation func() error) error {
	deadline := time.Now().Add(busyWait)
	for {
		err := operation()
		var sqliteErr *sqlite.Error
		if !errors.As(err, &sqliteErr) || sqliteErr.Code()&0xff != sqlite3.SQLITE_BUSY || time.Now().After(deadline) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}
