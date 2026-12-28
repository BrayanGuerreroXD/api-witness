package store

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// backupName matches what follows the database name in the name of a copy made
// before a migration: .v<schema>-<time>-<process>.bak.
var backupName = regexp.MustCompile(`^\.v\d+-(\d+)-\d+\.bak$`)

// backupFiles returns the copies of the database at path, oldest first.
func backupFiles(path string) ([]string, error) {
	dir, base := filepath.Split(path)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("list backups: %w", err)
	}
	made := map[string]int64{}
	var out []string
	for _, entry := range entries {
		rest, ours := strings.CutPrefix(entry.Name(), base)
		match := backupName.FindStringSubmatch(rest)
		if !ours || match == nil || !entry.Type().IsRegular() {
			continue
		}
		file := filepath.Join(dir, entry.Name())
		made[file], _ = strconv.ParseInt(match[1], 10, 64) // digits by the pattern
		out = append(out, file)
	}
	slices.SortFunc(out, func(a, b string) int { return int(min(max(made[a]-made[b], -1), 1)) })
	return out, nil
}

// removeBackups deletes the copies of the database at path, except the keep
// newest ones.
func removeBackups(path string, keep int) error {
	files, err := backupFiles(path)
	if err != nil {
		return err
	}
	var failures []error
	for _, file := range files[:max(len(files)-keep, 0)] {
		if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			failures = append(failures, fmt.Errorf("delete a backup: %w", err))
		}
	}
	return errors.Join(failures...)
}

// Purge removes what deleted rows left behind: the free pages of the database,
// its write-ahead log and the copies made before migrations. Call it after a
// deletion the user asked for.
func (db *DB) Purge(ctx context.Context) error {
	err := retryBusy(ctx, func() error {
		_, err := db.sql.ExecContext(ctx, `VACUUM`)
		return err
	})
	if err != nil {
		return fmt.Errorf("compact the database: %w", err)
	}
	var busy, logged, moved int
	row := db.sql.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	if err := row.Scan(&busy, &logged, &moved); err != nil {
		return fmt.Errorf("empty the write-ahead log: %w", err)
	}
	if busy != 0 {
		return errors.New("the database is in use, so a copy of deleted data may remain: " +
			"close other ApiWitness windows and commands, and delete again")
	}
	return removeBackups(db.path, 0)
}
