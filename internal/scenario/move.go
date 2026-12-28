package scenario

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// files are the operations that move scenarios, replaced by tests to make them
// fail.
type files struct {
	link   func(source, target string) error
	create func(path string, data []byte) error
	remove func(path string) error
}

func diskFiles() files { return files{link: os.Link, create: createFile, remove: os.Remove} }

// move renames a file without ever overwriting. Where a link cannot be made,
// as across volumes, the content is copied.
func (f files) move(source, target string) error {
	err := f.link(source, target)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%w: %s", ErrExists, target)
	}
	if err != nil {
		data, err := readRegular(source)
		if err != nil {
			return err
		}
		if err := f.create(target, data); err != nil {
			return err
		}
	}
	if err := f.remove(source); err != nil {
		return errors.Join(fmt.Errorf("remove %s: %w", source, err), f.remove(target))
	}
	return nil
}

// Approve moves a draft among the approved scenarios (SC-17). expectedHash is
// that of the content the person reviewed. The returned hash is the one to
// store with the approval. An existing scenario is never overwritten.
func (s *Store) Approve(ctx context.Context, id, expectedHash string) (File, error) {
	draft, err := s.Read(ctx, id, true)
	if err != nil {
		return File{}, err
	}
	if draft.Problem != nil {
		return File{}, fmt.Errorf("approve scenario: %w", draft.Problem)
	}
	target, err := s.path(id, false)
	if err != nil {
		return File{}, err
	}
	if draft.Hash != expectedHash {
		return File{}, &ConflictError{Path: draft.Path, Current: draft.Data, CurrentHash: draft.Hash}
	}
	if _, err := os.Lstat(target); !errors.Is(err, fs.ErrNotExist) {
		return File{}, errors.Join(fmt.Errorf("%w: %s", ErrExists, filepath.Base(target)), err)
	}
	if err := diskFiles().move(draft.Path, target); err != nil {
		return File{}, fmt.Errorf("approve scenario: %w", err)
	}
	return readFile(target, id, false)
}
