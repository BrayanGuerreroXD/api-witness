package core

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

// factCache keeps the facts and gaps of one open database. Every write of them
// records a change, by any process, so the id of the latest change says whether
// they are still current.
type factCache struct {
	mu    sync.Mutex
	db    *store.DB
	at    int64
	facts []knowledge.Fact
	gaps  []knowledge.Gap

	// The sources as they were when the facts were last checked against them,
	// and the change id of then. Guarded by Service.indexMu.
	checked   string
	checkedAt int64
}

func (s *Service) factsOf(id string, db *store.DB) *factCache {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.facts[id]
	if c == nil || c.db != db {
		c = &factCache{db: db, at: -1, checkedAt: -1}
		s.facts[id] = c
	}
	return c
}

// lastChange is the id of the latest change recorded in the database.
func (db *projectDB) lastChange(ctx context.Context) (id int64, err error) {
	err = db.SQL().QueryRowContext(ctx, `SELECT coalesce(max(id), 0) FROM changes`).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("read the last change: %w", err)
	}
	return id, nil
}

// everything returns all facts and gaps of a project, reading them again only
// after a change.
func (db *projectDB) everything(ctx context.Context) ([]knowledge.Fact, []knowledge.Gap, error) {
	c := db.cache
	c.mu.Lock()
	defer c.mu.Unlock()
	// Read before the facts: a write in between is noticed the next time.
	at, err := db.lastChange(ctx)
	if err != nil {
		return nil, nil, wrap(err)
	}
	if at != c.at {
		facts, _, err := db.Facts(ctx, store.FactFilter{})
		if err != nil {
			return nil, nil, wrap(err)
		}
		gaps, _, err := db.Gaps(ctx, store.GapFilter{})
		if err != nil {
			return nil, nil, wrap(err)
		}
		c.facts, c.gaps, c.at = facts, gaps, at
	}
	return slices.Clone(c.facts), slices.Clone(c.gaps), nil
}
