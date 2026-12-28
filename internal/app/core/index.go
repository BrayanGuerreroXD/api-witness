package core

import (
	"context"

	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

// projectDB is the database of one project.
type projectDB struct {
	*store.DB
	cache *factCache
}

// index reads the project as it is now; only changed files are parsed. The
// caller holds indexMu while it uses the result.
func (s *Service) index(ctx context.Context, p registered, options reader.Options) (*reader.Index, error) {
	root, err := project.NewRoot(p.cfg.Root)
	if err != nil {
		return nil, wrap(err)
	}
	index, err := reader.Build(ctx, root, options, s.cache(p.id), nil)
	if err != nil {
		return nil, wrap(err)
	}
	return index, nil
}

// refresh marks the facts whose cited source changed since the analysis (KM-9).
// It parses nothing when no file changed and no fact is stale.
func (s *Service) refresh(ctx context.Context, p registered, db *projectDB) (err error) {
	root, err := project.NewRoot(p.cfg.Root)
	if err != nil {
		return nil // the folder is gone: show what is stored
	}
	s.indexMu.Lock()
	defer s.indexMu.Unlock()
	// Unchanged files and facts need no second look: hashing them is what
	// takes long.
	stamp, settled, err := reader.Stamp(ctx, root, s.readerOptions(p))
	if err != nil {
		return wrap(err)
	}
	changed, err := db.lastChange(ctx)
	if err != nil {
		return wrap(err)
	}
	if db.cache.checked == stamp && db.cache.checkedAt == changed {
		return nil
	}
	defer func() {
		if err != nil || !settled {
			return
		}
		if at, atErr := db.lastChange(ctx); atErr == nil {
			db.cache.checked, db.cache.checkedAt = stamp, at
		}
	}()
	digest, err := reader.Digest(ctx, root, s.readerOptions(p))
	if err != nil {
		return wrap(err)
	}
	stored, err := meta(ctx, db.DB, analysisKey)
	if err != nil {
		return wrap(err)
	}
	stale, err := db.staleCount(ctx)
	if err != nil {
		return wrap(err)
	}
	if stored == "" || (stored == s.analysisState(digest) && stale == 0) {
		return nil
	}
	index, err := s.index(ctx, p, s.readerOptions(p))
	if err != nil {
		return err
	}
	_, err = db.RefreshFreshness(ctx, lookup{index})
	return wrap(err)
}
