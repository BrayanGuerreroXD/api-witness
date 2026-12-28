package scenario

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Entry is a scenario file as its folder lists it, without its content.
type Entry struct {
	ID      string
	Path    string
	Draft   bool
	Size    int64
	ModTime time.Time
}

// Entries lists the files in the order of List without opening any, so that a
// caller can tell which changed since it last read them.
func (s *Store) Entries(ctx context.Context) ([]Entry, error) {
	var out []Entry
	for _, draft := range []bool{false, true} {
		folder := s.folder(draft)
		names, err := scenarioNames(folder)
		if err != nil {
			return nil, err
		}
		slices.Sort(names)
		for _, name := range names {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			path := filepath.Join(folder, name)
			info, err := os.Lstat(path)
			if errors.Is(err, fs.ErrNotExist) {
				continue // removed while listing
			}
			if err != nil {
				return nil, err
			}
			out = append(out, Entry{
				ID: strings.TrimSuffix(name, FileSuffix), Path: path, Draft: draft,
				Size: info.Size(), ModTime: info.ModTime(),
			})
		}
	}
	return out, nil
}
