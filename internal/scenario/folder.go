package scenario

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// What to do with existing files when the folder changes (SC-8).
const (
	FolderMove = "move"
	FolderKeep = "keep"
)

// ErrChoiceRequired means files exist and neither move nor keep was chosen.
var ErrChoiceRequired = errors.New("the folder has scenarios: choose to move or keep them")

// CountFiles returns how many scenario files, drafts included, a folder holds.
func CountFiles(dir string) (int, error) {
	names, err := relativeFiles(dir)
	return len(names), err
}

func relativeFiles(dir string) ([]string, error) {
	var all []string
	for _, sub := range []string{"", DraftsDir} {
		names, err := scenarioNames(filepath.Join(dir, sub))
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			all = append(all, filepath.Join(sub, name))
		}
	}
	return all, nil
}

// ChangeFolder prepares the change of the scenario folder from one path to
// another. With FolderMove every file moves or none does, and nothing is
// overwritten; with FolderKeep the files stay. It returns the moved files,
// relative to the folders. The caller records the new setting.
func ChangeFolder(ctx context.Context, from, to, existing string) ([]string, error) {
	return diskFiles().changeFolder(ctx, from, to, existing)
}

func (f files) changeFolder(ctx context.Context, from, to, existing string) ([]string, error) {
	switch existing {
	case "", FolderMove, FolderKeep:
	default:
		return nil, fmt.Errorf("existing files: choose %s or %s", FolderMove, FolderKeep)
	}
	if from == "" || to == "" {
		return nil, errors.New("change scenario folder: a folder is empty")
	}
	if existing == FolderKeep || sameFolder(from, to) {
		return nil, nil
	}
	names, err := relativeFiles(from)
	if err != nil || len(names) == 0 {
		return nil, err
	}
	if existing == "" {
		return nil, ErrChoiceRequired
	}
	if sameFolder(filepath.Join(from, DraftsDir), to) || sameFolder(from, filepath.Join(to, DraftsDir)) {
		return nil, errors.New("change scenario folder: a folder cannot move into its own drafts")
	}
	if err := checkTargets(to, names); err != nil {
		return nil, err
	}

	// Copy everything first, and remove the sources only when all are safe.
	copied := map[string][]byte{}
	undo := func(cause error) error {
		for name := range copied {
			cause = errors.Join(cause, f.remove(filepath.Join(to, name)))
		}
		return fmt.Errorf("move scenarios: nothing was moved: %w", cause)
	}
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, undo(err)
		}
		data, err := readRegular(filepath.Join(from, name))
		if err != nil {
			return nil, undo(err)
		}
		target := filepath.Join(to, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil { //nolint:gosec // scenario files are documents the user shares and versions
			return nil, undo(err)
		}
		if err := f.create(target, data); err != nil {
			return nil, undo(err)
		}
		copied[name] = data
	}
	for _, name := range names {
		data, err := readRegular(filepath.Join(from, name))
		if err != nil || Hash(data) != Hash(copied[name]) {
			return nil, undo(errors.Join(fmt.Errorf("%s changed while moving", name), err))
		}
	}
	for i, name := range names {
		if err := f.remove(filepath.Join(from, name)); err != nil {
			// Put back what was removed before taking the copies away.
			for _, done := range names[:i] {
				if back := createFile(filepath.Join(from, done), copied[done]); back != nil {
					// Keep every copy rather than lose a file.
					return nil, fmt.Errorf("move scenarios: copies remain in %s: %w", to, errors.Join(err, back))
				}
			}
			return nil, undo(err)
		}
	}
	return names, nil
}

// checkTargets makes sure that no file would be overwritten.
func checkTargets(to string, names []string) error {
	var taken []string
	for _, name := range names {
		_, err := os.Lstat(filepath.Join(to, name))
		switch {
		case err == nil:
			taken = append(taken, filepath.ToSlash(name))
		case !errors.Is(err, fs.ErrNotExist):
			return fmt.Errorf("move scenarios: %w", err)
		}
	}
	if len(taken) > 0 {
		return fmt.Errorf("%w in %s, nothing was moved: %s", ErrExists, to, strings.Join(taken, ", "))
	}
	return nil
}

// sameFolder reports whether two paths name one folder.
func sameFolder(a, b string) bool {
	x, errA := os.Stat(a)
	y, errB := os.Stat(b)
	if errA == nil && errB == nil {
		return os.SameFile(x, y)
	}
	p, errA := filepath.Abs(a)
	q, errB := filepath.Abs(b)
	return errA == nil && errB == nil && p == q
}
