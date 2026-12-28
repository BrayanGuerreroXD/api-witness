package core

import (
	"context"

	"github.com/brayanguerrero/apiwitness/internal/project"
	"github.com/brayanguerrero/apiwitness/internal/reader"
	"github.com/brayanguerrero/apiwitness/internal/store"
)

// projectDB is the database of one project.
type projectDB struct{ *store.DB }

// index reads the project as it is now; only changed files are parsed. The
// caller holds indexMu while it uses the result.
func (s *Service) index(ctx context.Context, p registered) (*reader.Index, error) {
	root, err := project.NewRoot(p.cfg.Root)
	if err != nil {
		return nil, wrap(err)
	}
	index, err := reader.Build(ctx, root, reader.Options{Exclude: p.cfg.Exclude}, s.cache(p.id), nil)
	if err != nil {
		return nil, wrap(err)
	}
	return index, nil
}

// refresh marks the facts whose cited source changed since the analysis (KM-9).
// It parses nothing when no file changed and no fact is stale.
func (s *Service) refresh(ctx context.Context, p registered, db *projectDB) error {
	root, err := project.NewRoot(p.cfg.Root)
	if err != nil {
		return nil // the folder is gone: show what is stored
	}
	s.indexMu.Lock()
	defer s.indexMu.Unlock()
	digest, err := sourceDigest(ctx, root, reader.Options{Exclude: p.cfg.Exclude})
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
	index, err := s.index(ctx, p)
	if err != nil {
		return err
	}
	_, err = db.RefreshFreshness(ctx, lookup{index})
	return wrap(err)
}
