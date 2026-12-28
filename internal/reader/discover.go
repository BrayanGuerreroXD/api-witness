// Package reader turns the files of a project into an index of symbols and
// imports. It reads through project.Root, runs nothing from the project and
// uses no network.
package reader

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// MaxFileSize is the size above which a file is skipped.
const MaxFileSize = 1 << 20

// sniffSize is how much of a file is searched for a NUL byte.
const sniffSize = 8000

// Options configures discovery and indexing.
type Options struct {
	// Exclude lists globs of paths to skip, besides the built-in folders.
	Exclude []string
	// Languages lists the languages whose sources are parsed; empty means all.
	Languages []syntax.Language
}

// SkipReason says why an entry was not read.
type SkipReason string

// The skip reasons.
const (
	SkipExcluded    SkipReason = "excluded"
	SkipTooLarge    SkipReason = "too_large"
	SkipBinary      SkipReason = "binary"
	SkipSecret      SkipReason = "secret"
	SkipOutsideRoot SkipReason = "outside_root"
	SkipLink        SkipReason = "link" // inside the root: the target is read at its own path
	SkipUnreadable  SkipReason = "unreadable"
	SkipIrregular   SkipReason = "irregular"    // a device, pipe or unusable name
	SkipNotRelevant SkipReason = "not_relevant" // never opened: nothing reads it
)

// Skipped is an entry that was not read. A skipped folder is listed once. The
// files that are not relevant are only counted, in one entry without a path.
type Skipped struct {
	Path   string     `json:"path"`
	Reason SkipReason `json:"reason"`
	Count  int        `json:"count,omitempty"`
}

// Discover returns the files the product reads and the entries it left out,
// both sorted, with slash-separated paths relative to the root. Links and
// junctions are never followed.
func Discover(ctx context.Context, root *project.Root, opts Options) ([]string, []Skipped, error) {
	paths, skipped, err := walk(ctx, root, opts)
	if err != nil {
		return nil, nil, err
	}
	reasons := make([]SkipReason, len(paths))
	forEach(ctx, len(paths), func(i int) { _, reasons[i] = readFile(root, paths[i], sniffSize) })
	if err := ctx.Err(); err != nil {
		return nil, nil, fmt.Errorf("discover files: %w", err)
	}
	var files []string
	for i, p := range paths {
		if reasons[i] == "" {
			files = append(files, p)
		} else {
			skipped = append(skipped, Skipped{Path: p, Reason: reasons[i]})
		}
	}
	sortSkipped(skipped)
	return files, skipped, nil
}

// walk lists the files to read and the entries left out without opening any.
func walk(ctx context.Context, root *project.Root, opts Options) ([]string, []Skipped, error) {
	globs, err := compileGlobs(opts.Exclude)
	if err != nil {
		return nil, nil, err
	}
	var files []string
	var skipped []Skipped
	irrelevant := 0
	err = filepath.WalkDir(root.Dir(), func(abs string, entry fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if abs == root.Dir() {
			return walkErr
		}
		rel, err := filepath.Rel(root.Dir(), abs)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		reason := SkipUnreadable
		if walkErr == nil {
			reason = classify(root, rel, abs, entry, globs)
		}
		if reason == "" {
			if !entry.IsDir() {
				if opts.relevant(rel) {
					files = append(files, rel)
				} else {
					irrelevant++
				}
			}
			return nil
		}
		skipped = append(skipped, Skipped{Path: rel, Reason: reason})
		if entry != nil && entry.IsDir() {
			return fs.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("discover files: %w", err)
	}
	if irrelevant > 0 {
		skipped = append(skipped, Skipped{Reason: SkipNotRelevant, Count: irrelevant})
	}
	slices.Sort(files)
	sortSkipped(skipped)
	return files, skipped, nil
}

func sortSkipped(skipped []Skipped) {
	slices.SortFunc(skipped, func(a, b Skipped) int { return strings.Compare(a.Path, b.Path) })
}

// classify returns why an entry is left out, or "" to read it or walk into it.
func classify(root *project.Root, rel, abs string, entry fs.DirEntry, globs []*regexp.Regexp) SkipReason {
	name := entry.Name()
	switch {
	case isSecret(name):
		return SkipSecret
	case entry.IsDir() && (slices.Contains(excludedDirs, strings.ToLower(name)) || isBuildOutput(rel, abs)),
		slices.ContainsFunc(globs, func(re *regexp.Regexp) bool { return re.MatchString(rel) }):
		return SkipExcluded
	case strings.ContainsAny(name, `:\`):
		return SkipIrregular
	}
	if entry.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
		resolved, err := root.Resolve(rel)
		switch {
		case errors.Is(err, project.ErrOutsideRoot):
			return SkipOutsideRoot
		case errors.Is(err, project.ErrInvalidPath):
			return SkipIrregular
		case err != nil:
			return SkipUnreadable
		case resolved != abs || entry.Type()&fs.ModeSymlink != 0:
			return SkipLink
		}
	}
	if entry.IsDir() {
		return ""
	}
	if !entry.Type().IsRegular() && entry.Type()&fs.ModeIrregular == 0 {
		return SkipIrregular
	}
	return ""
}

// readFile returns up to limit bytes of a file, or why it cannot be read.
func readFile(root *project.Root, rel string, limit int64) ([]byte, SkipReason) {
	f, err := root.Open(rel)
	switch {
	case errors.Is(err, project.ErrOutsideRoot):
		return nil, SkipOutsideRoot
	case errors.Is(err, project.ErrInvalidPath):
		return nil, SkipIrregular
	case err != nil:
		return nil, SkipUnreadable
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, SkipUnreadable
	}
	if info.Size() > MaxFileSize {
		return nil, SkipTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil {
		return nil, SkipUnreadable
	}
	if bytes.IndexByte(data[:min(len(data), sniffSize)], 0) >= 0 {
		return nil, SkipBinary
	}
	return data, ""
}
