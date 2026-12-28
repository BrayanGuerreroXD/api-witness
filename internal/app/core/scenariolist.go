package core

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// listSettle is how old a file must be before what was read of it is kept: a
// file written twice within the resolution of its time keeps its time.
const listSettle = 2 * time.Second

// listed is what a list shows of one file, kept while its size and time stay.
type listed struct {
	size    int64
	modTime time.Time
	row     app.ScenarioSummary // Approved is decided on every list
	hash    string
}

// listCache keeps the rows of the scenario files of all projects, so that a
// long list is not read and parsed again every time.
type listCache struct {
	mu   sync.Mutex
	rows map[string]listed // by path
}

func (c *listCache) get(e scenario.Entry) (listed, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	row, ok := c.rows[e.Path]
	return row, ok && row.size == e.Size && row.modTime.Equal(e.ModTime)
}

func (c *listCache) put(e scenario.Entry, row listed) {
	if time.Since(e.ModTime) < listSettle {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rows == nil {
		c.rows = map[string]listed{}
	}
	c.rows[e.Path] = row
}

// summaryOf describes a file, without its approval.
func summaryOf(f scenario.File) app.ScenarioSummary {
	out := app.ScenarioSummary{ID: f.ID, File: f.Path, Draft: f.Draft}
	if f.Document != nil {
		out.Name, out.CreatedBy = f.Document.Scenario.Name, f.Document.Scenario.CreatedBy
	}
	if f.Problem != nil {
		out.Problem = f.Problem.Error()
	}
	return out
}

// approved applies SC-18: a scenario that was ever approved as a draft stays
// approved only while its content is that one, and an agent's scenario that
// never was needs it.
func approved(row app.ScenarioSummary, hash, approvedHash string) bool {
	switch {
	case row.Draft || row.Problem != "":
		return false
	case approvedHash != "":
		return approvedHash == hash
	}
	return !strings.HasPrefix(row.CreatedBy, agentPrefix)
}

// rows returns the row of every entry, reading the changed files in parallel.
// A file removed meanwhile is left out.
func (s *Service) rows(ctx context.Context, store *scenario.Store, entries []scenario.Entry) ([]*listed, error) {
	out := make([]*listed, len(entries))
	var wait sync.WaitGroup
	var failed sync.Once
	var failure error
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i, e := range entries {
		if row, ok := s.list.get(e); ok {
			out[i] = &row
			continue
		}
		slots <- struct{}{}
		wait.Go(func() {
			defer func() { <-slots }()
			f, err := store.Read(ctx, e.ID, e.Draft)
			if errors.Is(err, scenario.ErrNotFound) {
				return
			}
			if err != nil {
				failed.Do(func() { failure = err })
				return
			}
			row := listed{size: e.Size, modTime: e.ModTime, row: summaryOf(f), hash: f.Hash}
			s.list.put(e, row)
			out[i] = &row
		})
	}
	wait.Wait()
	return out, failure
}

// approvedHashes returns the content hash of every approved scenario.
func (db *projectDB) approvedHashes(ctx context.Context) (map[string]string, error) {
	rows, err := db.SQL().QueryContext(ctx, `SELECT scenario_id, hash FROM scenario_approvals`)
	if err != nil {
		return nil, fmt.Errorf("read approvals: %w", err)
	}
	defer func() { _ = rows.Close() }() // read only
	out := map[string]string{}
	for rows.Next() {
		var id, hash string
		if err := rows.Scan(&id, &hash); err != nil {
			return nil, fmt.Errorf("read approval: %w", err)
		}
		out[id] = hash
	}
	return out, rows.Err()
}
