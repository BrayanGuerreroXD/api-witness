package reader

import "sync"

// CacheStats counts what a cache saved and what had to be parsed.
type CacheStats struct {
	Reused int // files taken from the cache
	Parsed int // files parsed and stored
}

// Cache keeps parse results by path and content hash, so that unchanged files
// are not parsed again (RD-5). It must be safe for concurrent use.
//
// A parsed tree is not persisted: a cache lives as long as its process, and the
// first analysis of a second process parses every source file again. To avoid
// that analysis altogether, a caller can store Index.Digest with the facts it
// found and compare it on the next start.
//
// Cached trees are shared by the indexes built with one cache, so those indexes
// must not be queried by different goroutines at the same time.
type Cache interface {
	Load(path, hash string) (*File, bool)
	Store(file *File)
	Stats() CacheStats
}

// MemoryCache is a Cache held in memory, one entry per path.
type MemoryCache struct {
	mu    sync.Mutex
	files map[string]*File
	stats CacheStats
}

// NewMemoryCache returns an empty cache.
func NewMemoryCache() *MemoryCache { return &MemoryCache{files: map[string]*File{}} }

// Load returns the parse result of a path if its content is unchanged.
func (c *MemoryCache) Load(path, hash string) (*File, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f, ok := c.files[path]
	if !ok || f.Hash != hash {
		return nil, false
	}
	c.stats.Reused++
	return f, true
}

// Store keeps the parse result of a file.
func (c *MemoryCache) Store(file *File) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.files[file.Path] = file
	c.stats.Parsed++
}

// Stats returns the counters since the cache was made.
func (c *MemoryCache) Stats() CacheStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stats
}
