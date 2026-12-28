// Package project holds the rules about the analysed project folder. Root is
// the only way the code reads project files.
package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// The errors that confinement reports, wrapped with the path concerned.
var (
	ErrInvalidPath = errors.New("path is not a plain relative path")
	ErrOutsideRoot = errors.New("path leaves the project root")
)

// maxLinks bounds the links followed while resolving one path.
const maxLinks = 40

// Root is a project folder that reads are confined to. It is immutable and
// safe for concurrent use.
type Root struct {
	dir  string // real path: absolute, with links and junctions resolved
	info fs.FileInfo
}

// NewRoot opens the folder dir as a project root.
func NewRoot(dir string) (*Root, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("project root %q: %w", dir, err)
	}
	volume := filepath.VolumeName(abs)
	resolved, _, err := follow(volume+string(filepath.Separator), split(abs[len(volume):]))
	if err != nil {
		return nil, fmt.Errorf("project root %q: %w", dir, err)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return nil, fmt.Errorf("project root %q: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("project root %q: not a folder", dir)
	}
	return &Root{dir: resolved, info: info}, nil
}

// Dir returns the real absolute path of the root.
func (r *Root) Dir() string { return r.dir }

// Resolve returns the real absolute path of rel, a path relative to the root.
// It fails with ErrInvalidPath for absolute paths, "..", alternate data
// streams and device names, and with ErrOutsideRoot when a symlink or a
// junction leads out of the root. The path must exist.
func (r *Root) Resolve(rel string) (string, error) {
	if err := checkRelative(rel); err != nil {
		return "", err
	}
	resolved, linked, err := follow(r.dir, split(rel))
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", rel, err)
	}
	// Without a link the path was built below the root, one real folder at a
	// time, so only a followed link needs the comparison.
	if linked && !r.contains(resolved) {
		return "", fmt.Errorf("resolve %q: %w", rel, ErrOutsideRoot)
	}
	return resolved, nil
}

// Open opens rel for reading, under the rules of Resolve.
//
// os.Root is not used: it refuses every Windows junction, also one that stays
// inside the project, and on Windows it opens every folder of the path, which
// costs several times more than looking at their attributes.
func (r *Root) Open(rel string) (*os.File, error) {
	abs, err := r.Resolve(rel)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil, fmt.Errorf("open %q: %w", rel, err)
	}
	return f, nil
}

// contains reports whether a real path is the root or lies under it. Folders
// are compared as files, so letter case and short names do not matter.
func (r *Root) contains(path string) bool {
	for {
		if path == r.dir {
			return true
		}
		if info, err := os.Stat(path); err == nil && os.SameFile(info, r.info) {
			return true
		}
		parent := filepath.Dir(path)
		if parent == path {
			return false
		}
		path = parent
	}
}

func split(path string) []string {
	return strings.FieldsFunc(path, func(c rune) bool { return c == '/' || c == filepath.Separator })
}

// checkRelative applies the Windows rules on every system, so that a project
// behaves the same everywhere.
func checkRelative(rel string) error {
	invalid := func(why string) error { return fmt.Errorf("%q: %s: %w", rel, why, ErrInvalidPath) }
	switch {
	case rel == "":
		return invalid("empty")
	case filepath.IsAbs(rel) || rel[0] == '/' || rel[0] == '\\':
		return invalid("absolute")
	case strings.ContainsAny(rel, ":\x00"):
		return invalid("drive or data stream")
	}
	for _, part := range strings.FieldsFunc(rel, func(c rune) bool { return c == '/' || c == '\\' }) {
		switch {
		case part == ".":
		case part == "..":
			return invalid("parent folder")
		case strings.TrimRight(part, " .") != part:
			return invalid("trailing dot or space")
		case isDevice(part):
			return invalid("device name")
		}
	}
	return nil
}

// isDevice reports whether Windows would open a device instead of a file.
func isDevice(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	for _, prefix := range []string{"COM", "LPT"} {
		if digit, ok := strings.CutPrefix(base, prefix); ok {
			switch digit {
			case "1", "2", "3", "4", "5", "6", "7", "8", "9", "¹", "²", "³":
				return true
			}
		}
	}
	return false
}

// follow walks parts from the real folder dir, replacing every symlink and
// junction by its target. filepath.EvalSymlinks is not used because it does
// not follow Windows junctions. linked reports that a link, or a reparse point
// of another kind, was met.
func follow(dir string, parts []string) (resolved string, linked bool, err error) {
	links := 0
	for len(parts) > 0 {
		part := parts[0]
		parts = parts[1:]
		switch part {
		case ".":
			continue
		case "..": // only from a link target
			dir = filepath.Dir(dir)
			continue
		}
		next := filepath.Join(dir, part)
		info, err := os.Lstat(next)
		if err != nil {
			return "", linked, err
		}
		if info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) == 0 {
			dir = next
			continue
		}
		linked = true
		target, err := os.Readlink(next)
		if err != nil {
			if info.Mode()&fs.ModeSymlink != 0 {
				return "", linked, err
			}
			dir = next // a reparse point that redirects nowhere, such as a cloud file
			continue
		}
		if links++; links > maxLinks {
			return "", linked, errors.New("too many links")
		}
		volume := filepath.VolumeName(target)
		switch {
		case filepath.IsAbs(target):
			dir = volume + string(filepath.Separator)
			target = target[len(volume):]
		case target != "" && os.IsPathSeparator(target[0]):
			dir = filepath.VolumeName(dir) + string(filepath.Separator)
		}
		parts = append(split(target), parts...)
	}
	return dir, linked, nil
}
