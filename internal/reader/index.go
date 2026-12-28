package reader

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"runtime"
	"slices"
	"sync"

	"github.com/brayanguerrero/apiwitness/internal/project"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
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

// Build reads and parses the project, at most GOMAXPROCS files at a time. A
// file that cannot be read is listed in Skipped. A nil cache keeps nothing and
// a nil progress is not called; progress calls never overlap. Cancelling ctx
// makes Build fail; indexes built earlier stay valid.
func Build(ctx context.Context, root *project.Root, opts Options, cache Cache, progress func(Progress)) (*Index, error) {
	paths, skipped, err := Discover(ctx, root, opts)
	if err != nil {
		return nil, fmt.Errorf("build index: %w", err)
	}
	if cache == nil {
		cache = NewMemoryCache()
	}
	ix := &Index{root: root, files: map[string]*File{}, skipped: skipped, symbols: map[string][]Symbol{}}

	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		done     int
		firstErr error
	)
	jobs := make(chan string)
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for path := range jobs {
				if ctx.Err() != nil {
					continue
				}
				file, reason, err := load(ctx, root, path, cache)
				mu.Lock()
				done++
				switch {
				case err != nil:
					if firstErr == nil {
						firstErr = err
					}
				case reason != "":
					ix.skipped = append(ix.skipped, Skipped{Path: path, Reason: reason})
				default:
					ix.files[path] = file
				}
				if progress != nil && err == nil {
					progress(Progress{Done: done, Total: len(paths), Path: path})
				}
				mu.Unlock()
			}
		})
	}
	for _, path := range paths {
		if ctx.Err() != nil {
			break
		}
		jobs <- path
	}
	close(jobs)
	wg.Wait()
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

// load reads one file and parses it unless the cache has it.
func load(ctx context.Context, root *project.Root, path string, cache Cache) (*File, SkipReason, error) {
	// One byte more than the limit shows a file that grew since discovery.
	content, reason := readFile(root, path, MaxFileSize+1)
	if reason == "" && len(content) > MaxFileSize {
		reason = SkipTooLarge
	}
	if reason != "" {
		return nil, reason, nil
	}
	sum := sha256.Sum256(content)
	hash := "sha256:" + hex.EncodeToString(sum[:])
	language, source := syntax.ForFile(path)
	if !source {
		return &File{Path: path, Hash: hash, content: content}, "", nil
	}
	if f, ok := cache.Load(path, hash); ok {
		return f, "", nil
	}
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
	h := sha256.New()
	for _, path := range ix.paths {
		fmt.Fprintf(h, "%s\x00%s\n", path, ix.files[path].Hash)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}
