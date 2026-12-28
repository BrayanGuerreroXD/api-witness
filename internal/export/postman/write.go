package postman

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrExists is matched by errors.Is when a file would be replaced without
// permission.
var ErrExists = errors.New("file already exists")

// Write saves the files in dir and returns their paths. Without overwrite it
// writes nothing if any of them exists (RN-18).
func Write(ctx context.Context, dir string, files []File, overwrite bool) ([]string, error) {
	paths := make([]string, len(files))
	for i, f := range files {
		if !filepath.IsLocal(f.Name) || filepath.Base(f.Name) != f.Name {
			return nil, fmt.Errorf("write export: %q is not a file name", f.Name)
		}
		paths[i] = filepath.Join(dir, f.Name)
		if overwrite {
			continue
		}
		switch _, err := os.Lstat(paths[i]); {
		case err == nil:
			return nil, fmt.Errorf("write %s: %w", paths[i], ErrExists)
		case !errors.Is(err, fs.ErrNotExist):
			return nil, fmt.Errorf("check %s: %w", paths[i], err)
		}
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create the export folder: %w", err)
	}
	for i, f := range files {
		if err := ctx.Err(); err != nil {
			return paths[:i], fmt.Errorf("write export: %w", err)
		}
		if err := writeFile(paths[i], f.Data, overwrite); err != nil {
			return paths[:i], err
		}
	}
	return paths, nil
}

func writeFile(path string, data []byte, overwrite bool) (err error) {
	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if overwrite {
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}
	file, err := os.OpenFile(path, flags, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("write %s: %w", path, ErrExists)
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", path, closeErr)
		}
	}()
	if _, err = file.Write(data); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
