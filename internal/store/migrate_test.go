package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func openAt(t *testing.T, path string, migrations []migration) *DB {
	t.Helper()
	db, err := open(context.Background(), path, migrations)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func backups(t *testing.T, path string) []string {
	t.Helper()
	found, err := filepath.Glob(path + ".*.bak")
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func queryString(t *testing.T, db *DB, query string) string {
	t.Helper()
	var value string
	if err := db.SQL().QueryRow(query).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestOpenCreatesSchema(t *testing.T) {
	// Characters that mean something in a URI must stay part of the name.
	path := filepath.Join(t.TempDir(), "a #100% & b", "apiwitness.db")
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}

	tables := queryString(t, db, `SELECT group_concat(name) FROM
		(SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name)`)
	want := "approvals,changes,facts,files,gaps,meta,observations,runs,scenario_approvals,schema_migrations,traces"
	if tables != want {
		t.Errorf("tables = %s, want %s", tables, want)
	}
	if got := queryString(t, db, "PRAGMA journal_mode"); got != "wal" {
		t.Errorf("journal_mode = %s", got)
	}
	if got := queryString(t, db, "PRAGMA foreign_keys"); got != "1" {
		t.Errorf("foreign_keys = %s", got)
	}
	if got := queryString(t, db, "PRAGMA busy_timeout"); got != "5000" {
		t.Errorf("busy_timeout = %s", got)
	}
	if found := backups(t, path); len(found) != 0 {
		t.Errorf("a new database was backed up: %v", found)
	}
}

func TestMigrateBacksUpExistingDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.db")
	first := []migration{{1, "1", "CREATE TABLE a (v TEXT); INSERT INTO a VALUES ('kept')"}}
	second := append(slices.Clone(first), migration{2, "2", "CREATE TABLE b (v TEXT)"})

	if err := openAt(t, path, first).Close(); err != nil {
		t.Fatal(err)
	}
	openAt(t, path, second)

	found := backups(t, path)
	if len(found) != 1 {
		t.Fatalf("backups = %v, want one", found)
	}
	copied := openAt(t, found[0], first)
	if got := queryString(t, copied, "SELECT v FROM a"); got != "kept" {
		t.Errorf("backup holds %q", got)
	}
	if got := queryString(t, copied, "SELECT max(version) FROM schema_migrations"); got != "1" {
		t.Errorf("backup version = %s, want 1", got)
	}

	openAt(t, path, second)
	if len(backups(t, path)) != 1 {
		t.Error("an up to date database was backed up again")
	}
}

func TestFailedMigrationChangesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.db")
	first := []migration{{1, "1", "CREATE TABLE a (v TEXT)"}}
	if err := openAt(t, path, first).Close(); err != nil {
		t.Fatal(err)
	}
	broken := append(slices.Clone(first),
		migration{2, "2", "CREATE TABLE b (v TEXT)"}, migration{3, "3", "not sql"})
	if _, err := open(context.Background(), path, broken); err == nil || !strings.Contains(err.Error(), "apply migration 3") {
		t.Fatalf("open error = %v", err)
	}
	db := openAt(t, path, first)
	if got := queryString(t, db, "SELECT count(*) FROM sqlite_master WHERE name = 'b'"); got != "0" {
		t.Error("a failed migration left a table behind")
	}
}

func TestAC_AR_7_NewerSchemaIsRefusedAndUnchanged(t *testing.T) {
	for _, journal := range []string{"wal", "delete"} {
		t.Run(journal, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "x.db")
			newer(t, path, journal)
			before := fileHash(t, path)

			_, err := Open(context.Background(), path)
			if !errors.Is(err, ErrNewerSchema) || !strings.Contains(err.Error(), "schema version 99") {
				t.Fatalf("Open error = %v, want a newer schema error", err)
			}
			if fileHash(t, path) != before {
				t.Error("the refused database file changed")
			}
			if found := backups(t, path); len(found) != 0 {
				t.Errorf("unexpected backups: %v", found)
			}
		})
	}
}

// newer creates a database as a later version of ApiWitness might leave it.
func newer(t *testing.T, path, journal string) {
	t.Helper()
	handle, err := sql.Open("sqlite", dataSource(path, "_pragma=journal_mode("+journal+")"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := handle.Close(); err != nil {
			t.Fatal(err)
		}
	}()
	_, err = handle.Exec(`CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, name TEXT, applied_at TEXT);
		INSERT INTO schema_migrations VALUES (99, 'future', '')`)
	if err != nil {
		t.Fatal(err)
	}
}

func fileHash(t *testing.T, path string) [sha256.Size]byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(data)
}
