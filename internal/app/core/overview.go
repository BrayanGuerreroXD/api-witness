package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

func (db *projectDB) staleCount(ctx context.Context) (n int, err error) {
	err = db.SQL().QueryRowContext(ctx, `SELECT count(*) FROM facts WHERE stale = 1`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count stale facts: %w", err)
	}
	return n, nil
}

func (db *projectDB) analyzedAt(ctx context.Context) (time.Time, error) {
	var at sql.NullString
	if err := db.SQL().QueryRowContext(ctx, `SELECT max(analyzed_at) FROM files`).Scan(&at); err != nil {
		return time.Time{}, fmt.Errorf("read analysis time: %w", err)
	}
	if !at.Valid {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, at.String)
}

// lastRuns is how many runs the overview of a project shows.
const lastRuns = 5

// GetProject returns the overview of a project.
func (s *Service) GetProject(ctx context.Context, req app.ProjectRequest) (app.ProjectView, error) {
	var none app.ProjectView
	p, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	if err := s.refresh(ctx, p, db); err != nil {
		return none, err
	}
	view := app.ProjectView{ProjectSummary: p.summary()}
	var errs [8]error
	view.Frameworks, errs[0] = db.Frameworks(ctx)
	_, view.Operations, errs[1] = db.Facts(ctx, store.FactFilter{Kind: knowledge.KindOperation, Page: store.Page{Limit: 1}})
	_, view.Facts, errs[2] = db.Facts(ctx, store.FactFilter{Page: store.Page{Limit: 1}})
	var gaps []knowledge.Gap
	gaps, view.Gaps, errs[3] = db.Gaps(ctx, store.GapFilter{})
	view.StaleFacts, errs[4] = db.staleCount(ctx)
	view.AnalyzedAt, errs[5] = db.analyzedAt(ctx)
	history := runner.NewHistory(db.DB, config.History{})
	view.LastRuns, errs[6] = runSummaries(ctx, history, "", lastRuns)
	view.Notes, errs[7] = db.notes(ctx)
	if err := errors.Join(errs[:]...); err != nil {
		return none, wrap(err)
	}
	for _, gap := range gaps {
		if view.GapsByReason == nil {
			view.GapsByReason = map[app.GapReason]int{}
		}
		view.GapsByReason[gap.Reason]++
	}
	switch {
	case view.AnalyzedAt.IsZero():
		view.NextAction = "analyse the project"
	case view.StaleFacts > 0:
		view.NextAction = "analyse again: some facts no longer match the source"
	case view.Operations == 0:
		view.NextAction = "check that the project uses a supported framework"
	case view.Gaps > 0:
		view.NextAction = "review the gaps"
	default:
		view.NextAction = "create a scenario"
	}
	return view, nil
}
