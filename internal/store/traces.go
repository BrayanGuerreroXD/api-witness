package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// Trace is an accepted trace of an agent.
type Trace struct {
	ID        string          `json:"id"`
	GapID     string          `json:"gap_id"`
	CreatedAt time.Time       `json:"created_at"`
	Document  json.RawMessage `json:"document,omitempty"` // the submitted trace
}

// SaveTrace stores an accepted trace together with the fact it concludes. The
// conclusion must carry trace evidence with the id of the trace. A conclusion
// that disagrees with a stored fact is stored beside it, and both are linked.
func (db *DB) SaveTrace(ctx context.Context, trace Trace, conclusion knowledge.Fact) error {
	proof := traceOnly(conclusion)
	if trace.ID == "" || trace.GapID == "" || trace.CreatedAt.IsZero() ||
		!slices.ContainsFunc(proof.Evidence, func(e knowledge.Evidence) bool { return e.Trace.ID == trace.ID }) {
		return errors.New("save trace: id, gap, time and matching trace evidence are required")
	}
	if err := conclusion.Validate(); err != nil {
		return fmt.Errorf("save trace: %w", err)
	}
	err := db.WithTx(ctx, func(tx *sql.Tx) error {
		const put = `INSERT INTO traces (id, gap_id, body, created_at) VALUES (?, ?, ?, ?)`
		at := trace.CreatedAt.UTC().Format(time.RFC3339Nano)
		if _, err := tx.ExecContext(ctx, put, trace.ID, trace.GapID, encode(trace), at); err != nil {
			return fmt.Errorf("store trace: %w", err)
		}
		facts, err := loadFacts(ctx, tx)
		if err != nil {
			return err
		}
		switch i := compatible(facts, proof); {
		case i < 0:
			facts = appendFact(facts, conclusion)
		case facts[i].Stale && len(traceOnly(facts[i]).Evidence) == len(facts[i].Evidence):
			// A new trace replaces the outdated ones.
			facts[i].Evidence, facts[i].Stale = proof.Evidence, false
		default:
			facts[i].Evidence = addTraces(facts[i].Evidence, proof.Evidence)
		}
		if err := writeFacts(ctx, tx, facts); err != nil {
			return err
		}
		return Notify(tx, TopicTraces)
	})
	if err != nil {
		return fmt.Errorf("save trace %q: %w", trace.ID, err)
	}
	return nil
}

// Trace returns one accepted trace, or ErrNotFound.
func (db *DB) Trace(ctx context.Context, id string) (Trace, error) {
	return selectOne[Trace](ctx, db.sql, "traces", id)
}

// Traces returns the accepted traces of a gap, or all of them when gapID is
// empty, ordered by id, and how many match in all.
func (db *DB) Traces(ctx context.Context, gapID string, page Page) ([]Trace, int, error) {
	return selectPage[Trace](ctx, db.sql, "traces", page, map[string]string{"gap_id": gapID})
}

// RecordObservation records what a run step showed about the outcomes of the
// operation of the run, as decided by knowledge.Observe, and returns the facts
// it observed. It returns none when the step says nothing about any fact.
func (db *DB) RecordObservation(ctx context.Context, stepCondition knowledge.Condition,
	status int, run knowledge.Run) (observed []knowledge.Fact, err error) {
	err = db.WithTx(ctx, func(tx *sql.Tx) error {
		outcomes, _, err := selectPage[knowledge.Fact](ctx, tx, "facts", Page{},
			map[string]string{"operation": run.Operation, "kind": string(knowledge.KindOutcome)})
		if err != nil {
			return err
		}
		observed = knowledge.Observe(outcomes, stepCondition, status, run)
		if len(observed) == 0 {
			return nil
		}
		const add = `INSERT INTO observations (fact_id, run_id, step_id, environment, result, at)
			VALUES (?, ?, ?, ?, ?, ?)`
		for _, fact := range observed {
			o := fact.Observation
			if _, err := tx.ExecContext(ctx, add, fact.ID, o.RunID, o.StepID, o.Environment, o.Result,
				o.At.UTC().Format(time.RFC3339Nano)); err != nil {
				return fmt.Errorf("store observation: %w", err)
			}
			if err := putFact(ctx, tx, fact); err != nil {
				return err
			}
		}
		return Notify(tx, TopicKnowledge)
	})
	if err != nil {
		return nil, fmt.Errorf("record observation of %q: %w", run.Operation, err)
	}
	return observed, nil
}

// traceOnly returns a copy of f that keeps only its trace evidence and, being
// a conclusion alone, no conflict links.
func traceOnly(f knowledge.Fact) knowledge.Fact {
	f.Evidence = slices.DeleteFunc(slices.Clone(f.Evidence), func(e knowledge.Evidence) bool {
		return e.Type != knowledge.EvidenceTrace || e.Trace == nil
	})
	f.Conflicts, f.ProposedBy, f.Stale = nil, "", false
	return f
}

// addTraces appends the trace records that evidence does not hold yet.
func addTraces(evidence, traces []knowledge.Evidence) []knowledge.Evidence {
	evidence = slices.Clone(evidence)
	for _, t := range traces {
		if !slices.ContainsFunc(evidence, func(e knowledge.Evidence) bool {
			return e.Trace != nil && e.Trace.ID == t.Trace.ID
		}) {
			evidence = append(evidence, t)
		}
	}
	return evidence
}

// settleTraces checks the traces of a fact one by one. Outdated records are
// dropped from the fact when a current one remains; otherwise they stay and
// the fact is stale. The traces themselves are never deleted.
func settleTraces(f knowledge.Fact, lookup knowledge.SnippetLookup) knowledge.Fact {
	var others, fresh, outdated []knowledge.Evidence
	for _, e := range f.Evidence {
		if e.Trace == nil {
			others = append(others, e)
			continue
		}
		checked := knowledge.Refresh(knowledge.Fact{Evidence: []knowledge.Evidence{e}}, lookup)
		if checked.Stale {
			outdated = append(outdated, checked.Evidence...)
		} else {
			fresh = append(fresh, checked.Evidence...)
		}
	}
	if len(fresh) > 0 {
		f.Evidence = append(others, fresh...)
		return f
	}
	f.Evidence = append(others, outdated...)
	f.Stale = f.Stale || len(outdated) > 0
	return f
}

// traceGroups returns, per gap, the ids of the facts its traces conclude.
func traceGroups(ctx context.Context, tx *sql.Tx, facts []knowledge.Fact) ([][]string, error) {
	traces, _, err := selectPage[Trace](ctx, tx, "traces", Page{}, nil)
	if err != nil {
		return nil, err
	}
	gaps := map[string]string{}
	for _, t := range traces {
		gaps[t.ID] = t.GapID
	}
	byGap := map[string][]string{}
	for _, f := range facts {
		for _, e := range f.Evidence {
			if e.Trace != nil && gaps[e.Trace.ID] != "" {
				byGap[gaps[e.Trace.ID]] = append(byGap[gaps[e.Trace.ID]], f.ID)
			}
		}
	}
	var groups [][]string
	for _, group := range byGap {
		groups = append(groups, group)
	}
	return groups, nil
}
