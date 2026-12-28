package scenario

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
)

const (
	// FileSuffix ends the name of every scenario file.
	FileSuffix = ".scenario.yaml"
	// DraftsDir is the subfolder for scenarios submitted by agents (SC-16).
	DraftsDir = "drafts"
	maxIDSize = 100
)

// Errors of the scenario store.
var (
	ErrNotFound  = errors.New("scenario not found")
	ErrExists    = errors.New("a scenario file already exists")
	ErrInvalidID = errors.New("invalid scenario id")
)

var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// FileName returns the name of the file of a scenario. It refuses an id that
// could reach outside the scenario folder or is not a usable file name.
func FileName(id string) (string, error) {
	if len(id) > maxIDSize || !idPattern.MatchString(id) || config.SanitizeName(id) != id {
		return "", fmt.Errorf("%w %q: use lower case letters, digits and dashes", ErrInvalidID, id)
	}
	return id + FileSuffix, nil
}

// File is a scenario file as it was read.
type File struct {
	ID    string // from the file name
	Path  string
	Draft bool
	Data  []byte
	Hash  string // of Data
	// Document is nil when the file cannot be read as a scenario.
	Document *Document
	// Problem says why, or that the id in the file differs from its name.
	Problem error
}

// Store reads and writes the scenario files of one folder. It keeps nothing in
// memory, so changes made by other programs are always seen (SC-11).
type Store struct{ dir string }

// NewStore returns a store for the folder, which need not exist yet.
func NewStore(dir string) *Store { return &Store{dir: dir} }

// Dir returns the folder of the store.
func (s *Store) Dir() string { return s.dir }

func (s *Store) folder(draft bool) string {
	if draft {
		return filepath.Join(s.dir, DraftsDir)
	}
	return s.dir
}

func (s *Store) path(id string, draft bool) (string, error) {
	name, err := FileName(id)
	if err != nil {
		return "", err
	}
	return filepath.Join(s.folder(draft), name), nil
}

// Read returns one scenario file. A file that is not a valid scenario is
// returned with its Problem set.
func (s *Store) Read(ctx context.Context, id string, draft bool) (File, error) {
	if err := ctx.Err(); err != nil {
		return File{}, err
	}
	path, err := s.path(id, draft)
	if err != nil {
		return File{}, err
	}
	return readFile(path, id, draft)
}

func readFile(path, id string, draft bool) (File, error) {
	data, err := readRegular(path)
	if errors.Is(err, fs.ErrNotExist) {
		return File{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if err != nil {
		return File{}, err
	}
	f := File{ID: id, Path: path, Draft: draft, Data: data, Hash: Hash(data)}
	f.Document, f.Problem = Decode(path, data)
	if f.Document != nil && f.Document.Scenario.ID != id {
		f.Problem = fmt.Errorf("%s: the id %q differs from the file name", path, f.Document.Scenario.ID)
	}
	return f, nil
}

// readRegular reads a plain file of limited size. Links are refused, because
// they could point outside the scenario folder.
func readRegular(path string) (data []byte, err error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("read scenario: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("read scenario %s: not a regular file", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read scenario: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	// One byte more than allowed lets Decode report the size.
	data, err = io.ReadAll(io.LimitReader(file, MaxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("read scenario %s: %w", path, err)
	}
	return data, nil
}

// scenarioNames lists the scenario files directly inside a folder. A missing
// folder has none.
func scenarioNames(folder string) ([]string, error) {
	info, err := os.Lstat(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list scenarios: %w", err)
	}
	// The chosen folder may be a link; its drafts subfolder may not.
	if filepath.Base(folder) == DraftsDir && !info.IsDir() {
		return nil, fmt.Errorf("list scenarios: %s is not a folder", folder)
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, fmt.Errorf("list scenarios: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), FileSuffix) {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

// List returns the approved files and then the drafts, each sorted by name.
func (s *Store) List(ctx context.Context) ([]File, error) {
	var files []File
	for _, draft := range []bool{false, true} {
		names, err := scenarioNames(s.folder(draft))
		if err != nil {
			return nil, err
		}
		slices.Sort(names)
		for _, name := range names {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			id := strings.TrimSuffix(name, FileSuffix)
			f, err := readFile(filepath.Join(s.folder(draft), name), id, draft)
			if errors.Is(err, ErrNotFound) {
				continue // removed while listing
			}
			if err != nil {
				return nil, err
			}
			files = append(files, f)
		}
	}
	return files, nil
}
