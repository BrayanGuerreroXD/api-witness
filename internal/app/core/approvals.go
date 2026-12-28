package core

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

const (
	// approvalTTL is how long a run request waits for a person.
	approvalTTL = 15 * time.Minute
	// approvalPrefix starts the id of a run request, unlike a run id.
	approvalPrefix = "request-"
	// codeAlphabet has no characters that look alike (0 O, 1 I L).
	codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	codeLength   = 6
)

// shortCode returns the code a person types to approve.
func shortCode() (string, error) {
	code := make([]byte, codeLength)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		if err != nil {
			return "", fmt.Errorf("make a code: %w", err)
		}
		code[i] = codeAlphabet[n.Int64()]
	}
	return string(code), nil
}

// environmentHash changes with anything of an environment's configuration.
func environmentHash(env config.Environment) (string, error) {
	data, err := json.Marshal(env)
	if err != nil {
		return "", fmt.Errorf("hash the environment: %w", err)
	}
	return scenario.Hash(data), nil
}

// RequestRun creates a pending request. It sends nothing. One request is
// pending per scenario and environment: asking again for the same content
// returns it, and a changed content replaces it.
func (s *Service) RequestRun(ctx context.Context, req app.RunRequestByAgent) (app.ApprovalView, error) {
	var none app.ApprovalView
	if strings.TrimSpace(req.RequestedBy) == "" {
		return none, invalid("the requester is missing", "name the agent in requested_by")
	}
	r, err := s.runnable(ctx, req.ProjectID, req.ScenarioID, req.Environment)
	if err != nil {
		return none, err
	}
	summary, err := r.w.summary(ctx, r.file)
	if err != nil {
		return none, err
	}
	if summary.Draft || !summary.Approved {
		return none, failure(app.CodeApprovalRequired, "the scenario is not approved",
			"ask the user to approve it under Scenarios in the app, or with apiwitness drafts approve "+req.ScenarioID)
	}
	hash, err := environmentHash(r.env)
	if err != nil {
		return none, wrap(err)
	}
	code, err := shortCode()
	if err != nil {
		return none, wrap(err)
	}
	now := s.opts.Now().UTC().Truncate(time.Second)
	wanted := approval{
		id: approvalPrefix + strings.ToLower(rand.Text()), state: app.StatusPending, code: code,
		createdAt: now, expires: now.Add(approvalTTL),
		body: approvalBody{RequestedBy: req.RequestedBy, EnvironmentHash: hash, Plan: planOf(r, req.Environment)},
	}
	stored, err := r.w.db.request(ctx, wanted, now)
	if err != nil {
		return none, wrap(err)
	}
	return stored.view(now), nil
}

// request stores a run request, or returns the pending one that asks the same.
func (db *projectDB) request(ctx context.Context, a approval, now time.Time) (approval, error) {
	out := a
	body, err := json.Marshal(a.body)
	if err != nil {
		return out, fmt.Errorf("encode run request: %w", err)
	}
	plan := a.body.Plan
	err = db.WithTx(ctx, func(tx *sql.Tx) error {
		const pending = selectApprovals + ` AND state = ? AND expires_at > ? AND scenario_id = ? AND environment = ?`
		old, err := scanApproval(tx.QueryRowContext(ctx, pending,
			app.StatusPending, stamp(now), plan.ScenarioID, plan.Environment))
		switch {
		case err == nil && old.body.Plan.ScenarioHash == plan.ScenarioHash &&
			old.body.EnvironmentHash == a.body.EnvironmentHash:
			out = old
			return nil
		case err != nil && !errors.Is(err, sql.ErrNoRows):
			return fmt.Errorf("find the pending request: %w", err)
		}
		const replace = `UPDATE approvals SET state = ?, decided_at = ?
			WHERE kind = ? AND state = ? AND scenario_id = ? AND environment = ?`
		if _, err := tx.ExecContext(ctx, replace, app.StatusExpired, stamp(now),
			runKind, app.StatusPending, plan.ScenarioID, plan.Environment); err != nil {
			return fmt.Errorf("replace the pending request: %w", err)
		}
		const put = `INSERT INTO approvals
			(id, kind, scenario_id, scenario_hash, environment, state, code, body, created_at, expires_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
		if _, err := tx.ExecContext(ctx, put, a.id, runKind, plan.ScenarioID, plan.ScenarioHash, plan.Environment,
			a.state, a.code, string(body), stamp(a.createdAt), stamp(a.expires)); err != nil {
			return fmt.Errorf("save run request: %w", err)
		}
		return store.Notify(tx, topicApprovals)
	})
	return out, err
}

// ListApprovals lists run requests, newest first.
func (s *Service) ListApprovals(ctx context.Context, req app.ListApprovalsRequest) (app.Page[app.ApprovalView], error) {
	var none app.Page[app.ApprovalView]
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	stored, err := db.approvals(ctx)
	if err != nil {
		return none, wrap(err)
	}
	now := s.opts.Now()
	var all []app.ApprovalView
	for _, a := range stored {
		if view := a.view(now); req.State == "" || view.State == req.State {
			all = append(all, view)
		}
	}
	return paginate(all, req.PageRequest)
}

// openRequest returns a request that still waits for a decision.
func (s *Service) openRequest(ctx context.Context, req app.DecisionRequest) (approval, *projectDB, error) {
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return approval{}, nil, err
	}
	a, err := db.approval(ctx, req.ApprovalID)
	if err != nil {
		return approval{}, nil, err
	}
	switch state := a.at(s.opts.Now()); state {
	case app.StatusPending:
		return a, db, nil
	case app.StatusExpired:
		return a, nil, expired("the run request has expired")
	default:
		return a, nil, decided()
	}
}

func expired(message string) error {
	return failure(app.CodeApprovalExpired, message, "ask the agent to request the run again")
}

func decided() error {
	return failure(app.CodeConflict, "the run request was already decided", approvalsHint+" its state")
}

// unchanged voids a request whose scenario or environment differs from what
// it was made for (CL-13).
func (s *Service) unchanged(ctx context.Context, db *projectDB, a approval, fileHash string, env config.Environment) error {
	hash, err := environmentHash(env)
	if err != nil {
		return wrap(err)
	}
	if fileHash == a.body.Plan.ScenarioHash && hash == a.body.EnvironmentHash {
		return nil
	}
	if _, err := db.decide(ctx, a.id, app.StatusExpired, s.opts.Now()); err != nil {
		return wrap(err)
	}
	return expired("the scenario or the environment changed since the request, so it is void")
}

// ApproveRun approves a request and performs its single run. The caller is a
// surface where a person typed the code; agents have no way here.
func (s *Service) ApproveRun(ctx context.Context, req app.DecisionRequest, progress app.ProgressFunc) (app.RunView, error) {
	var none app.RunView
	a, db, err := s.openRequest(ctx, req)
	if err != nil {
		return none, err
	}
	if !strings.EqualFold(strings.TrimSpace(req.Code), a.code) {
		return none, invalid("the code does not match", "type the code shown with the request")
	}
	plan := a.body.Plan
	cfg, err := s.config()
	if err != nil {
		return none, err
	}
	p, err := s.project(req.ProjectID)
	if err != nil {
		return none, err
	}
	w, err := s.workspace(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	// A missing file or environment is a change too.
	file, err := w.find(ctx, plan.ScenarioID)
	if err != nil && !errors.Is(err, app.Error{Code: app.CodeNotFound}) {
		return none, err
	}
	if err := s.unchanged(ctx, db, a, file.Hash, cfg.Projects[p.id].Environments[plan.Environment]); err != nil {
		return none, err
	}

	claimed := false
	// claim runs after everything is read again and before anything is sent.
	claim := func(r runnable) error {
		if err := s.unchanged(ctx, db, a, r.file.Hash, r.env); err != nil {
			return err
		}
		won, err := db.decide(ctx, a.id, app.StatusRunning, s.opts.Now())
		if err != nil {
			return wrap(err)
		}
		if !won {
			return decided()
		}
		claimed = true
		return nil
	}
	view, err := s.run(ctx, app.RunRequest{
		ProjectID: req.ProjectID, ScenarioID: plan.ScenarioID, Environment: plan.Environment,
	}, progress, claim)
	if claimed {
		state, runID := app.StatusExpired, "" // nothing was sent, and it cannot be used again
		if view.Run != nil {
			state, runID = app.StatusFinished, view.Run.ID
		}
		if saveErr := db.conclude(context.WithoutCancel(ctx), a, state, runID); saveErr != nil && err == nil {
			err = wrap(saveErr)
		}
	}
	view.ApprovalID = a.id
	return view, err
}

// RejectRun rejects a pending request.
func (s *Service) RejectRun(ctx context.Context, req app.DecisionRequest) error {
	a, db, err := s.openRequest(ctx, req)
	if err != nil {
		return err
	}
	won, err := db.decide(ctx, a.id, app.StatusRejected, s.opts.Now())
	if err != nil {
		return wrap(err)
	}
	if !won {
		return decided()
	}
	return nil
}

// lostRunNote explains a finished request that has no result.
const lostRunNote = "the process running it ended without recording a result; some requests may have " +
	"been sent, and it cannot run again: ask for a new run"

// requestedRun answers GetRun for the id of a run request.
func (s *Service) requestedRun(ctx context.Context, projectID, id string) (app.RunView, error) {
	var none app.RunView
	_, db, err := s.open(ctx, projectID)
	if err != nil {
		return none, err
	}
	a, err := db.approval(ctx, id)
	if err != nil {
		return none, err
	}
	out := app.RunView{Status: a.at(s.opts.Now()), ApprovalID: a.id}
	if out.Status != app.StatusFinished {
		return out, nil
	}
	if a.body.RunID == "" {
		out.Note = lostRunNote
		return out, nil
	}
	history, err := s.history(ctx, projectID)
	if err != nil {
		return none, err
	}
	run, err := history.Get(ctx, a.body.RunID)
	if err != nil {
		return none, wrap(err)
	}
	out.Run = &run
	return out, nil
}
