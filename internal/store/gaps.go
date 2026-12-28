package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const frameworksKey = "frameworks"

// File is an analysed project file.
type File struct {
	Path     string // relative to the project root, with slashes
	Hash     string
	Language string
	Size     int64
}

// Page selects part of an ordered list. A Limit of 0 means no limit.
type Page struct {
	Offset int
	Limit  int
}

// GapFilter selects gaps. Empty fields match everything.
type GapFilter struct {
	Operation string
	Reason    knowledge.GapReason
	Page
}

// Gaps returns the matching gaps ordered by id, and how many match in all. A
// gap matches an operation it belongs to or blocks.
func (db *DB) Gaps(ctx context.Context, filter GapFilter) ([]knowledge.Gap, int, error) {
	var blocked []clause
	if filter.Operation != "" {
		blocked = append(blocked, clause{
			sql:  "(operation = ? OR EXISTS (SELECT 1 FROM json_each(body, '$.blocks') WHERE value = ?))",
			args: []any{filter.Operation, filter.Operation},
		})
	}
	return selectPage[knowledge.Gap](ctx, db.sql, "gaps", filter.Page,
		map[string]string{"reason": string(filter.Reason)}, blocked...)
}

// Gap returns one gap, or ErrNotFound.
func (db *DB) Gap(ctx context.Context, id string) (knowledge.Gap, error) {
	return selectOne[knowledge.Gap](ctx, db.sql, "gaps", id)
}

// Frameworks returns the frameworks detected by the last analysis.
func (db *DB) Frameworks(ctx context.Context) ([]knowledge.Framework, error) {
	var body string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, frameworksKey).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	var frameworks []knowledge.Framework
	if err == nil {
		err = json.Unmarshal([]byte(body), &frameworks)
	}
	if err != nil {
		return nil, fmt.Errorf("read frameworks: %w", err)
	}
	return frameworks, nil
}

// Unchanged reports whether files are exactly those of the last analysis, with
// the same hashes.
func (db *DB) Unchanged(ctx context.Context, files []File) (unchanged bool, err error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT path, hash FROM files`)
	if err != nil {
		return false, fmt.Errorf("read files: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	stored := map[string]string{}
	for rows.Next() {
		var path, hash string
		if err := rows.Scan(&path, &hash); err != nil {
			return false, fmt.Errorf("read file: %w", err)
		}
		stored[path] = hash
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("read files: %w", err)
	}
	if len(stored) == 0 || len(stored) != len(files) {
		return false, nil
	}
	return !slices.ContainsFunc(files, func(f File) bool { return stored[f.Path] != f.Hash }), nil
}

// writeProject replaces the analysed files and the detected frameworks.
func writeProject(ctx context.Context, tx *sql.Tx, a Analysis) error {
	const putMeta = `INSERT OR REPLACE INTO meta (key, value) VALUES (?, ?)`
	if _, err := tx.ExecContext(ctx, putMeta, frameworksKey, encode(a.Extraction.Frameworks)); err != nil {
		return fmt.Errorf("save frameworks: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM files`); err != nil {
		return fmt.Errorf("replace files: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	const put = `INSERT INTO files (path, hash, language, size, analyzed_at) VALUES (?, ?, ?, ?, ?)`
	for _, f := range a.Files {
		if _, err := tx.ExecContext(ctx, put, f.Path, f.Hash, f.Language, f.Size, now); err != nil {
			return fmt.Errorf("save file %s: %w", f.Path, err)
		}
	}
	return nil
}

// writeGaps replaces the stored gaps. Gap ids ignore line numbers, so two
// different gaps may share one; the later ones get a number appended.
func writeGaps(ctx context.Context, tx *sql.Tx, gaps []knowledge.Gap) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM gaps`); err != nil {
		return fmt.Errorf("replace gaps: %w", err)
	}
	sorted := knowledge.Extraction{Gaps: slices.Clone(gaps)}
	for i := range sorted.Gaps { // sorting reorders these lists in place
		sorted.Gaps[i].Candidates = slices.Clone(sorted.Gaps[i].Candidates)
		sorted.Gaps[i].Blocks = slices.Clone(sorted.Gaps[i].Blocks)
	}
	knowledge.SortExtraction(&sorted)
	seen := map[string]int{}
	previous := ""
	const put = `INSERT INTO gaps (id, reason, operation, body) VALUES (?, ?, ?, ?)`
	for _, gap := range sorted.Gaps {
		body := encode(gap)
		if body == previous {
			continue
		}
		previous = body
		seen[gap.ID]++
		if n := seen[gap.ID]; n > 1 {
			gap.ID += "-" + strconv.Itoa(n)
		}
		if _, err := tx.ExecContext(ctx, put, gap.ID, gap.Reason, gap.Operation, encode(gap)); err != nil {
			return fmt.Errorf("save gap %q: %w", gap.ID, err)
		}
	}
	return nil
}

type rowsQuerier interface {
	querier
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// clause is one more condition of a query, with its arguments.
type clause struct {
	sql  string
	args []any
}

// selectPage decodes the body column of a table. table and the column names are
// constants of this package; empty values match everything.
func selectPage[T any](ctx context.Context, db rowsQuerier, table string, page Page,
	equals map[string]string, extra ...clause) (items []T, total int, err error) {
	var where []string
	var args []any
	for column, value := range equals {
		if value != "" {
			where = append(where, column+" = ?")
			args = append(args, value)
		}
	}
	for _, c := range extra {
		where = append(where, c.sql)
		args = append(args, c.args...)
	}
	from := " FROM " + table
	if len(where) > 0 {
		from += " WHERE " + strings.Join(where, " AND ")
	}
	if err := db.QueryRowContext(ctx, "SELECT count(*)"+from, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count %s: %w", table, err)
	}
	limit := page.Limit
	if limit <= 0 {
		limit = -1
	}
	query := "SELECT body" + from + " ORDER BY id LIMIT ? OFFSET ?"
	rows, err := db.QueryContext(ctx, query, append(args, limit, max(page.Offset, 0))...)
	if err != nil {
		return nil, 0, fmt.Errorf("read %s: %w", table, err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	for rows.Next() {
		var body string
		var item T
		if err := rows.Scan(&body); err != nil {
			return nil, 0, fmt.Errorf("read %s: %w", table, err)
		}
		if err := json.Unmarshal([]byte(body), &item); err != nil {
			return nil, 0, fmt.Errorf("decode %s: %w", table, err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("read %s: %w", table, err)
	}
	return items, total, nil
}

// selectOne decodes the body of the row with id.
func selectOne[T any](ctx context.Context, db querier, table, id string) (item T, err error) {
	var body string
	err = db.QueryRowContext(ctx, "SELECT body FROM "+table+" WHERE id = ?", id).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	if err == nil {
		err = json.Unmarshal([]byte(body), &item)
	}
	if err != nil {
		return item, fmt.Errorf("read %s %q: %w", table, id, err)
	}
	return item, nil
}
