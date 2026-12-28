package store

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// The change topics written by this package.
const (
	TopicKnowledge = "knowledge"
	TopicTraces    = "traces"
)

// ErrNotFound means that no record has the requested id.
var ErrNotFound = errors.New("not found")

// variantMark separates a fact id from the suffix given to a second fact that
// disagrees about the same subject, so that both stay stored (KM-10).
const variantMark = "~v"

// Analysis is the result of one analysis of a project.
type Analysis struct {
	Extraction knowledge.Extraction
	Files      []File // every file that was analysed
}

// SaveExtraction replaces, in one transaction, what the reader produced
// before. Accepted traces are kept: their facts are checked against lookup and
// marked stale, never deleted. Observations of facts that still exist are kept.
// On any error, including cancellation, the previous data remains.
func (db *DB) SaveExtraction(ctx context.Context, a Analysis, lookup knowledge.SnippetLookup) error {
	if lookup == nil {
		return errors.New("save extraction: a snippet lookup is required")
	}
	for _, f := range a.Extraction.Facts {
		if err := f.Validate(); err != nil {
			return fmt.Errorf("save extraction: %w", err)
		}
	}
	err := db.WithTx(ctx, func(tx *sql.Tx) error {
		old, err := loadFacts(ctx, tx)
		if err != nil {
			return err
		}
		facts := mergeFacts(a.Extraction.Facts, old, lookup)
		if err := writeFacts(ctx, tx, facts); err != nil {
			return err
		}
		if err := writeGaps(ctx, tx, a.Extraction.Gaps); err != nil {
			return err
		}
		if err := writeProject(ctx, tx, a); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return Notify(tx, TopicKnowledge)
	})
	if err != nil {
		return fmt.Errorf("save extraction: %w", err)
	}
	return nil
}

// FactFilter selects facts. Empty fields match everything.
type FactFilter struct {
	Operation string
	Kind      knowledge.FactKind
	Page
}

// Facts returns the matching facts ordered by id, and how many match in all.
func (db *DB) Facts(ctx context.Context, filter FactFilter) ([]knowledge.Fact, int, error) {
	return selectPage[knowledge.Fact](ctx, db.sql, "facts", filter.Page,
		map[string]string{"operation": filter.Operation, "kind": string(filter.Kind)})
}

// Fact returns one fact, or ErrNotFound.
func (db *DB) Fact(ctx context.Context, id string) (knowledge.Fact, error) {
	return selectOne[knowledge.Fact](ctx, db.sql, "facts", id)
}

// RefreshFreshness checks every stored fact against the current sources,
// without a new analysis, and returns how many facts changed.
func (db *DB) RefreshFreshness(ctx context.Context, lookup knowledge.SnippetLookup) (changed int, err error) {
	err = db.WithTx(ctx, func(tx *sql.Tx) error {
		facts, err := loadFacts(ctx, tx)
		if err != nil {
			return err
		}
		changed = 0
		for _, f := range facts {
			checked := knowledge.Refresh(f, lookup)
			before, after := encode(f), encode(checked)
			if before == after {
				continue
			}
			changed++
			if err := putFact(ctx, tx, checked); err != nil {
				return err
			}
		}
		if changed == 0 {
			return ctx.Err()
		}
		return Notify(tx, TopicKnowledge)
	})
	if err != nil {
		return 0, fmt.Errorf("refresh freshness: %w", err)
	}
	return changed, nil
}

// mergeFacts combines the facts of the reader with what must survive from the
// stored ones: trace evidence and observations.
func mergeFacts(read, old []knowledge.Fact, lookup knowledge.SnippetLookup) []knowledge.Fact {
	read = slices.Clone(read)
	slices.SortStableFunc(read, func(a, b knowledge.Fact) int {
		return cmp.Or(cmp.Compare(a.ID, b.ID), cmp.Compare(originRank(a), originRank(b)),
			cmp.Compare(encode(a.Value), encode(b.Value)))
	})
	var merged []knowledge.Fact
	for _, f := range read {
		if compatible(merged, f) < 0 {
			merged = appendFact(merged, f)
		}
	}
	traced := map[int]bool{}
	for _, f := range old {
		part := traceOnly(f)
		if len(part.Evidence) == 0 {
			continue
		}
		i := compatible(merged, part)
		if i < 0 {
			i = len(merged)
			merged = appendFact(merged, part)
		} else {
			merged[i].Evidence = addTraces(merged[i].Evidence, part.Evidence)
		}
		traced[i] = true
	}
	for i := range traced {
		merged[i] = settleTraces(merged[i], lookup)
	}
	observed := map[string]knowledge.Fact{}
	for _, f := range old {
		observed[f.ID] = f
	}
	for i, f := range merged {
		if before, ok := observed[f.ID]; ok && f.Observation == nil && !knowledge.Disagree(f, before) {
			merged[i].Observation = before.Observation
		}
	}
	return merged
}

// compatible returns the index of a fact about the same id that does not
// disagree with f, or -1.
func compatible(facts []knowledge.Fact, f knowledge.Fact) int {
	return slices.IndexFunc(facts, func(other knowledge.Fact) bool {
		return baseID(other.ID) == baseID(f.ID) && !knowledge.Disagree(other, f)
	})
}

// appendFact adds f, giving it a suffixed id when its own is taken.
func appendFact(facts []knowledge.Fact, f knowledge.Fact) []knowledge.Fact {
	f.ID = baseID(f.ID)
	if slices.ContainsFunc(facts, func(other knowledge.Fact) bool { return other.ID == f.ID }) {
		f.ID += variantMark + knowledge.HashSnippet(encode(f.Value))[len("sha256:"):][:8]
	}
	return append(facts, f)
}

func baseID(id string) string {
	base, _, _ := strings.Cut(id, variantMark)
	return base
}

func originRank(f knowledge.Fact) int {
	return slices.Index([]knowledge.Origin{
		knowledge.OriginDeclared, knowledge.OriginDerived, knowledge.OriginFrameworkRule,
		knowledge.OriginAgentTraced, knowledge.OriginHypothesis,
	}, f.Origin())
}

// encode returns the JSON of a value of the model, none of which can fail.
func encode(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

func loadFacts(ctx context.Context, tx *sql.Tx) ([]knowledge.Fact, error) {
	facts, _, err := selectPage[knowledge.Fact](ctx, tx, "facts", Page{}, nil)
	return facts, err
}

// writeFacts links conflicts, replaces the stored facts and drops the
// observations of facts that are gone.
func writeFacts(ctx context.Context, tx *sql.Tx, facts []knowledge.Fact) error {
	groups, err := traceGroups(ctx, tx, facts)
	if err != nil {
		return err
	}
	knowledge.LinkConflicts(facts, groups...)
	if _, err := tx.ExecContext(ctx, `DELETE FROM facts`); err != nil {
		return fmt.Errorf("replace facts: %w", err)
	}
	for _, f := range facts {
		if err := putFact(ctx, tx, f); err != nil {
			return err
		}
	}
	const prune = `DELETE FROM observations WHERE fact_id NOT IN (SELECT id FROM facts)`
	if _, err := tx.ExecContext(ctx, prune); err != nil {
		return fmt.Errorf("drop observations: %w", err)
	}
	return nil
}

func putFact(ctx context.Context, tx *sql.Tx, f knowledge.Fact) error {
	const put = `INSERT OR REPLACE INTO facts (id, kind, operation, subject, body, stale)
		VALUES (?, ?, ?, ?, ?, ?)`
	_, err := tx.ExecContext(ctx, put, f.ID, f.Kind, f.Operation, f.Subject, encode(f), f.Stale)
	if err != nil {
		return fmt.Errorf("save fact %q: %w", f.ID, err)
	}
	return nil
}
