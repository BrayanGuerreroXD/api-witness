package scenario

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrCommentLoss means saving would drop comments a person wrote and the caller
// did not allow it (SC-5).
var ErrCommentLoss = errors.New("saving would lose comments")

// ConflictError means the file changed since it was opened (SC-11). It holds
// both versions so that they can be shown.
type ConflictError struct {
	Path        string
	Current     []byte // nil when the file is gone
	CurrentHash string
	Proposed    []byte
}

func (e *ConflictError) Error() string {
	return e.Path + " changed since it was opened"
}

// SaveOptions say how a file may be written.
type SaveOptions struct {
	// ExpectedHash is the hash of the file as it was opened. It is empty for a
	// new file, which must not exist yet.
	ExpectedHash     string
	Draft            bool
	AllowCommentLoss bool
}

// Save writes a scenario given as a structure. An existing file is changed only
// where the scenario differs, and is not touched at all when it does not.
func (s *Store) Save(ctx context.Context, scenario Scenario, opts SaveOptions) (File, error) {
	return s.write(ctx, scenario.ID, opts, func(current []byte) ([]byte, error) {
		if current == nil {
			return Encode(scenario)
		}
		return Update(current, scenario)
	})
}

// SaveText writes a scenario given as file content, which is stored as it is.
func (s *Store) SaveText(ctx context.Context, data []byte, opts SaveOptions) (File, error) {
	doc, err := Decode("scenario", data)
	if err != nil {
		return File{}, err
	}
	return s.write(ctx, doc.Scenario.ID, opts, func([]byte) ([]byte, error) { return data, nil })
}

func (s *Store) write(ctx context.Context, id string, opts SaveOptions, content func(current []byte) ([]byte, error)) (File, error) {
	if err := ctx.Err(); err != nil {
		return File{}, err
	}
	path, err := s.path(id, opts.Draft)
	if err != nil {
		return File{}, err
	}
	var current []byte
	if opts.ExpectedHash != "" {
		current, err = readRegular(path)
		if errors.Is(err, fs.ErrNotExist) {
			data, err := content(nil)
			if err != nil {
				return File{}, err
			}
			return File{}, &ConflictError{Path: path, Proposed: data}
		}
		if err != nil {
			return File{}, err
		}
	}
	data, err := content(current)
	if err != nil {
		return File{}, err
	}
	if _, err := Decode(path, data); err != nil {
		return File{}, fmt.Errorf("save scenario: %w", err)
	}
	if current != nil {
		if got := Hash(current); got != opts.ExpectedHash {
			return File{}, &ConflictError{Path: path, Current: current, CurrentHash: got, Proposed: data}
		}
		if !opts.AllowCommentLoss && !CommentsPreserved(current, data) {
			return File{}, fmt.Errorf("%s: %w", path, ErrCommentLoss)
		}
		if Hash(data) == opts.ExpectedHash {
			return readFile(path, id, opts.Draft)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { //nolint:gosec // scenario files are documents the user shares and versions
		return File{}, fmt.Errorf("create scenario folder: %w", err)
	}
	if current == nil {
		err = createFile(path, data)
	} else {
		err = replaceFile(path, opts.ExpectedHash, data)
	}
	if err != nil {
		return File{}, err
	}
	return readFile(path, id, opts.Draft)
}

// createFile writes a new file and never overwrites one.
func createFile(path string, data []byte) (err error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // scenario files are documents the user shares and versions
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%w: %s", ErrExists, path)
	}
	if err != nil {
		return fmt.Errorf("create scenario: %w", err)
	}
	defer func() {
		err = errors.Join(err, file.Close())
		if err != nil {
			err = errors.Join(err, os.Remove(path))
		}
	}()
	if _, err := file.Write(data); err != nil {
		return fmt.Errorf("write scenario: %w", err)
	}
	return file.Sync()
}

// replaceFile swaps the content in one step, after checking once more that the
// file is still the one that was opened.
func replaceFile(path, expected string, data []byte) (err error) {
	// The temporary name does not end in FileSuffix, so it is never listed.
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary scenario: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("write scenario: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("flush scenario: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close scenario: %w", err)
	}
	current, err := readRegular(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err != nil || Hash(current) != expected {
		conflict := &ConflictError{Path: path, Current: current, Proposed: data}
		if current != nil {
			conflict.CurrentHash = Hash(current)
		}
		return conflict
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("replace scenario: %w", err)
	}
	return nil
}
