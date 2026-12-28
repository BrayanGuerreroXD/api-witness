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

	"github.com/brayanguerrero/apiwitness/internal/project"
)

// MaxFileSize is the size above which a file is skipped.
const MaxFileSize = 1 << 20

// sniffSize is how much of a file is searched for a NUL byte.
const sniffSize = 8000

// Options configures discovery and indexing.
type Options struct {
	// Exclude lists globs of paths to skip, besides the built-in folders.
	Exclude []string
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
	SkipIrregular   SkipReason = "irregular" // a device, pipe or unusable name
)

// Skipped is an entry that was not read. A skipped folder is listed once.
type Skipped struct {
	Path   string     `json:"path"`
	Reason SkipReason `json:"reason"`
}

// Discover walks the project and returns the files to read and the entries it
// left out, both sorted, with slash-separated paths relative to the root. Links
// and junctions are never followed.
func Discover(ctx context.Context, root *project.Root, opts Options) ([]string, []Skipped, error) {
	globs, err := compileGlobs(opts.Exclude)
	if err != nil {
		return nil, nil, err
	}
	var files []string
	var skipped []Skipped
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
				files = append(files, rel)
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
	_, reason := readFile(root, rel, sniffSize)
	return reason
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
