package store

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestOnlyTheNewestBackupIsKept(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "apiwitness.db")
	others := []string{"apiwitness.db", "apiwitness.db.bak", "apiwitness.db.v1.bak", "other.db.v1-1-1.bak", "x.v1-1-1.bak"}
	for _, name := range append([]string{
		"apiwitness.db.v1-300-7.bak", "apiwitness.db.v2-100-9.bak", "apiwitness.db.v1-200-8.bak",
	}, others...) {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		keep int
		want []string
	}{{1, []string{"apiwitness.db.v1-300-7.bak"}}, {0, nil}} {
		if err := removeBackups(path, tt.keep); err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, e := range entries {
			if !slices.Contains(others, e.Name()) {
				got = append(got, e.Name())
			}
		}
		if !slices.Equal(got, tt.want) || len(entries) != len(others)+len(tt.want) {
			t.Fatalf("keep %d: %v", tt.keep, got)
		}
	}
}

func TestAMigrationLeavesOneBackup(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "apiwitness.db")
	all, err := embeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	next := len(all) + 1
	for i, list := range [][]migration{
		all,
		append(slices.Clone(all), migration{version: next, name: "a", script: "CREATE TABLE a (x)"}),
		append(slices.Clone(all), migration{version: next, name: "a", script: "CREATE TABLE a (x)"},
			migration{version: next + 1, name: "b", script: "CREATE TABLE b (x)"}),
	} {
		db, err := open(ctx, path, list)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		files, err := backupFiles(path)
		if err != nil || len(files) != min(i, 1) {
			t.Fatalf("step %d: %v, %v", i, files, err)
		}
	}
}
