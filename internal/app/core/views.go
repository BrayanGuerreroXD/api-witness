package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/scenario"
)

// agentPrefix starts the created_by of a scenario written by an agent.
const agentPrefix = "agent:"

// workspace is what the scenario use cases work on.
type workspace struct {
	db    *projectDB
	store *scenario.Store
	facts scenario.FactSource
}

func (s *Service) workspace(ctx context.Context, id string) (workspace, error) {
	p, db, err := s.open(ctx, id)
	if err != nil {
		return workspace{}, err
	}
	dir, _, err := s.scenarioDir(p)
	if err != nil {
		return workspace{}, err
	}
	facts, _, err := db.everything(ctx)
	if err != nil {
		return workspace{}, err
	}
	return workspace{db: db, store: scenario.NewStore(dir), facts: scenario.NewFacts(facts)}, nil
}

// approvedHash returns the content hash stored with an approval, or "".
func (db *projectDB) approvedHash(ctx context.Context, id string) (hash string, err error) {
	err = db.SQL().QueryRowContext(ctx, `SELECT hash FROM scenario_approvals WHERE scenario_id = ?`, id).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read approval of %s: %w", id, err)
	}
	return hash, nil
}

func (db *projectDB) storeApproval(ctx context.Context, id, hash string, at time.Time) error {
	return db.WithTx(ctx, func(tx *sql.Tx) error {
		const put = `INSERT OR REPLACE INTO scenario_approvals (scenario_id, hash, approved_at) VALUES (?, ?, ?)`
		if _, err := tx.ExecContext(ctx, put, id, hash, at.UTC().Format(time.RFC3339)); err != nil {
			return fmt.Errorf("save approval of %s: %w", id, err)
		}
		return nil
	})
}

// summary describes a file. A scenario that was ever approved as a draft stays
// approved only while its content is that one (SC-18).
func (w workspace) summary(ctx context.Context, f scenario.File) (app.ScenarioSummary, error) {
	out := app.ScenarioSummary{ID: f.ID, File: f.Path, Draft: f.Draft}
	if f.Document != nil {
		out.Name, out.CreatedBy = f.Document.Scenario.Name, f.Document.Scenario.CreatedBy
	}
	if f.Problem != nil {
		out.Problem = f.Problem.Error()
	}
	hash, err := w.db.approvedHash(ctx, f.ID)
	if err != nil {
		return out, wrap(err)
	}
	switch {
	case f.Draft || f.Problem != nil:
	case hash != "":
		out.Approved = hash == f.Hash
	default:
		out.Approved = !strings.HasPrefix(out.CreatedBy, agentPrefix)
	}
	return out, nil
}

// view builds the view of a stored file.
func (w workspace) view(ctx context.Context, f scenario.File) (app.ScenarioView, error) {
	summary, err := w.summary(ctx, f)
	if err != nil {
		return app.ScenarioView{}, err
	}
	out := app.ScenarioView{ScenarioSummary: summary, YAML: string(f.Data), Hash: f.Hash}
	if f.Document == nil {
		out.Report = unreadable(f.Problem)
		return out, nil
	}
	out.Scenario = f.Document.Scenario
	out.Report = reportView(f.Document.Validate(w.facts))
	return out, nil
}

func reportView(r scenario.Report) app.ValidationReport {
	out := app.ValidationReport{Valid: r.Valid}
	for _, i := range r.Issues {
		out.Issues = append(out.Issues, app.Issue{
			Severity: i.Severity, Code: i.Code, StepID: i.StepID, Path: i.Path,
			Line: i.Line, Message: i.Message, Suggestion: i.Suggestion,
		})
	}
	for _, l := range r.Labels {
		out.Labels = append(out.Labels, app.AssertionLabel{
			StepID: l.StepID, Index: l.Index, Label: l.Label, Evidence: l.Evidence,
		})
	}
	return out
}

// unreadable reports why content is not a scenario.
func unreadable(err error) app.ValidationReport {
	var decode *scenario.DecodeError
	if !errors.As(err, &decode) {
		message := "the file is not a scenario"
		if err != nil {
			message = err.Error()
		}
		return app.ValidationReport{Issues: []app.Issue{{
			Severity: scenario.SeverityError, Code: "structure", Message: message,
		}}}
	}
	out := app.ValidationReport{}
	for _, p := range decode.Problems {
		out.Issues = append(out.Issues, app.Issue{
			Severity: scenario.SeverityError, Code: "structure", Path: p.Path, Line: p.Line, Message: p.Message,
		})
	}
	return out
}
