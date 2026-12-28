package scenario

import (
	"context"
	"errors"
	"fmt"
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
// caller can tell which changed since it last read them. Sizes and times come
// with the listing of the folder, which keeps thousands of files quick.
func (s *Store) Entries(ctx context.Context) ([]Entry, error) {
	var out []Entry
	for _, draft := range []bool{false, true} {
		folder := s.folder(draft)
		if info, err := os.Lstat(folder); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err == nil && draft && !info.IsDir() {
			return nil, fmt.Errorf("list scenarios: %s is not a folder", folder)
		}
		entries, err := os.ReadDir(folder) // sorted by name
		if err != nil {
			return nil, fmt.Errorf("list scenarios: %w", err)
		}
		from := len(out)
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			id, scenario := strings.CutSuffix(entry.Name(), FileSuffix)
			if !scenario || !entry.Type().IsRegular() {
				continue
			}
			info, err := entry.Info()
			if errors.Is(err, fs.ErrNotExist) {
				continue // removed while listing
			}
			if err != nil {
				return nil, fmt.Errorf("list scenarios: %w", err)
			}
			out = append(out, Entry{
				ID: id, Path: filepath.Join(folder, entry.Name()), Draft: draft,
				Size: info.Size(), ModTime: info.ModTime(),
			})
		}
		// The order of List is that of the file names.
		slices.SortStableFunc(out[from:], func(a, b Entry) int { return strings.Compare(a.ID+FileSuffix, b.ID+FileSuffix) })
	}
	return out, nil
}
