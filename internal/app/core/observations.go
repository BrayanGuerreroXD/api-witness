package core

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// observations returns the latest observation of a fact in each environment,
// ordered by environment. The status is kept only for the one the fact holds.
func (db *projectDB) observations(ctx context.Context, f knowledge.Fact) (out []knowledge.Observation, err error) {
	rows, err := db.SQL().QueryContext(ctx,
		`SELECT environment, result, run_id, step_id, at FROM observations WHERE fact_id = ? ORDER BY id`, f.ID)
	if err != nil {
		return nil, fmt.Errorf("read observations of %s: %w", f.ID, err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	latest := map[string]knowledge.Observation{}
	for rows.Next() {
		var o knowledge.Observation
		var at string
		if err := rows.Scan(&o.Environment, &o.Result, &o.RunID, &o.StepID, &at); err != nil {
			return nil, fmt.Errorf("read observation: %w", err)
		}
		if o.At, err = time.Parse(time.RFC3339Nano, at); err != nil {
			return nil, fmt.Errorf("read observation of %s: %w", f.ID, err)
		}
		if previous, seen := latest[o.Environment]; !seen || !o.At.Before(previous.At) {
			latest[o.Environment] = o
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read observations of %s: %w", f.ID, err)
	}
	for _, environment := range slices.Sorted(maps.Keys(latest)) {
		o := latest[environment]
		if last := f.Observation; last != nil && last.RunID == o.RunID && last.StepID == o.StepID {
			o.ObservedStatus = last.ObservedStatus
		}
		out = append(out, o)
	}
	return out, nil
}
