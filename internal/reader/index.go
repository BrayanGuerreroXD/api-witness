package reader

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"sync"

	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// Progress reports one file that has been indexed.
type Progress struct {
	Done, Total int
	Path        string
}

// Index is the symbol index of one project at one moment. Its trees must be
// used by one goroutine at a time.
type Index struct {
	root      *project.Root
	paths     []string
	files     map[string]*File
	skipped   []Skipped
	symbols   map[string][]Symbol // by qualified name, in path order
	childOnce sync.Once
	children  map[string][]Symbol // by qualified name of a supertype
}

// Build reads the project and parses its sources: many files are read at once
// and at most GOMAXPROCS are parsed. A file that cannot be read is listed in
// Skipped. A nil cache keeps nothing and a nil progress is not called; progress
// calls never overlap. Cancelling ctx makes Build fail; indexes built earlier
// stay valid.
func Build(ctx context.Context, root *project.Root, opts Options, cache Cache, progress func(Progress)) (*Index, error) {
	paths, skipped, err := walk(ctx, root, opts)
	if err != nil {
		return nil, fmt.Errorf("build index: %w", err)
	}
	if cache == nil {
		cache = NewMemoryCache()
	}
	ix := &Index{root: root, files: map[string]*File{}, skipped: skipped, symbols: map[string][]Symbol{}}

	var (
		mu       sync.Mutex
		done     int
		firstErr error
	)
	parsing := make(chan struct{}, runtime.GOMAXPROCS(0))
	forEach(ctx, len(paths), func(i int) {
		path := paths[i]
		file, reason, err := load(ctx, root, path, opts, cache, parsing)
		mu.Lock()
		defer mu.Unlock()
		done++
		switch {
		case err != nil:
			if firstErr == nil {
				firstErr = err
			}
			return
		case reason != "":
			ix.skipped = append(ix.skipped, Skipped{Path: path, Reason: reason})
		default:
			ix.files[path] = file
		}
		if progress != nil && ctx.Err() == nil {
			progress(Progress{Done: done, Total: len(paths), Path: path})
		}
	})
	// Wait for a call in progress: none is made after this.
	mu.Lock()
	defer mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("build index: %w", err)
	}
	if firstErr != nil {
		return nil, fmt.Errorf("build index: %w", firstErr)
	}

	for _, path := range paths {
		if f, ok := ix.files[path]; ok {
			ix.paths = append(ix.paths, path)
			for _, s := range f.Symbols {
				ix.symbols[s.Qualified] = append(ix.symbols[s.Qualified], s)
			}
		}
	}
	sortSkipped(ix.skipped)
	return ix, nil
}

// load reads one file and parses it unless the cache has it. parsing bounds how
// many files are parsed at once.
func load(ctx context.Context, root *project.Root, path string, opts Options, cache Cache,
	parsing chan struct{}) (*File, SkipReason, error) {
	content, reason := readWhole(root, path)
	if reason != "" {
		return nil, reason, nil
	}
	hash := contentHash(content)
	language, source := syntax.ForFile(path)
	if !source || !opts.parses(language) {
		return &File{Path: path, Hash: hash, content: content}, "", nil
	}
	if f, ok := cache.Load(path, hash); ok {
		return f, "", nil
	}
	select {
	case parsing <- struct{}{}:
	case <-ctx.Done():
		return nil, "", ctx.Err()
	}
	defer func() { <-parsing }()
	tree, err := syntax.Parse(ctx, language, content)
	if err != nil {
		return nil, "", fmt.Errorf("parse %s: %w", path, err)
	}
	f := &File{Path: path, Hash: hash, Language: language, Tree: tree, content: content}
	extract(f)
	cache.Store(f)
	return f, "", nil
}

// Root returns the project root the index was built from.
func (ix *Index) Root() *project.Root { return ix.root }

// Files returns the paths of the indexed files, sorted.
func (ix *Index) Files() []string { return slices.Clone(ix.paths) }

// Skipped returns the entries that were not read, sorted by path.
func (ix *Index) Skipped() []Skipped { return slices.Clone(ix.skipped) }

// File returns an indexed file.
func (ix *Index) File(path string) (*File, bool) {
	f, ok := ix.files[path]
	return f, ok
}

// Digest identifies the paths and contents of the indexed files.
func (ix *Index) Digest() string {
	hashes := make([]string, len(ix.paths))
	for i, p := range ix.paths {
		hashes[i] = ix.files[p].Hash
	}
	return digest(ix.paths, hashes)
}
