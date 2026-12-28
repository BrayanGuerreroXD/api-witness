package core

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

// runMargin is added to the step timeouts before a running request is given up.
const runMargin = 2 * time.Minute

// runKind marks the approvals table rows that are run requests.
const runKind = "run"

// The change topic of run requests.
const topicApprovals = "approvals"

// approvalBody is what a run request holds besides its indexed columns.
type approvalBody struct {
	RequestedBy     string      `json:"requested_by"`
	EnvironmentHash string      `json:"environment_hash"`
	Plan            app.RunPlan `json:"plan"`
	RunID           string      `json:"run_id,omitempty"`
}

// approval is one stored run request.
type approval struct {
	id, state, code    string
	createdAt, expires time.Time
	decided            time.Time // zero while pending
	body               approvalBody
}

// at gives the state at a moment: a pending request past its time is expired,
// and one running for longer than a run can take has finished, because the
// process that ran it ended without recording it.
func (a approval) at(now time.Time) string {
	switch {
	case a.state == app.StatusPending && !now.Before(a.expires):
		return app.StatusExpired
	case a.state == app.StatusRunning && !now.Before(a.decided.Add(a.longestRun())):
		return app.StatusFinished
	}
	return a.state
}

// longestRun is the most a run of the request can take: every step waiting for
// its whole timeout, plus a margin for what happens around the requests.
func (a approval) longestRun() time.Duration {
	return time.Duration(len(a.body.Plan.Requests))*runner.DefaultTimeout + runMargin
}

func (a approval) view(now time.Time) app.ApprovalView {
	return app.ApprovalView{
		ID: a.id, State: a.at(now), Code: a.code, RequestedBy: a.body.RequestedBy,
		CreatedAt: a.createdAt, ExpiresAt: a.expires, Plan: a.body.Plan,
	}
}

// stamp writes a time as the database keeps it; such texts sort by time.
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

const selectApprovals = `SELECT id, state, code, body, created_at, expires_at, decided_at FROM approvals WHERE kind = '` +
	runKind + `'`

func scanApproval(row interface{ Scan(...any) error }) (approval, error) {
	var a approval
	var body, created, expires string
	var decided sql.NullString
	if err := row.Scan(&a.id, &a.state, &a.code, &body, &created, &expires, &decided); err != nil {
		return a, err
	}
	var errCreated, errExpires, errDecided error
	a.createdAt, errCreated = time.Parse(time.RFC3339, created)
	a.expires, errExpires = time.Parse(time.RFC3339, expires)
	if decided.Valid {
		a.decided, errDecided = time.Parse(time.RFC3339, decided.String)
	}
	if err := errors.Join(errCreated, errExpires, errDecided, json.Unmarshal([]byte(body), &a.body)); err != nil {
		return a, fmt.Errorf("read run request %s: %w", a.id, err)
	}
	return a, nil
}

// approval reads one run request.
func (db *projectDB) approval(ctx context.Context, id string) (approval, error) {
	a, err := scanApproval(db.SQL().QueryRowContext(ctx, selectApprovals+` AND id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return a, notFound("no run request has the id "+id, "apiwitness approvals list shows the requests")
	}
	return a, wrap(err)
}

// approvals reads every run request, newest first.
func (db *projectDB) approvals(ctx context.Context) (out []approval, err error) {
	rows, err := db.SQL().QueryContext(ctx, selectApprovals+` ORDER BY created_at DESC, rowid DESC`)
	if err != nil {
		return nil, fmt.Errorf("list run requests: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		a, err := scanApproval(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// decide moves a pending, unexpired request to a state. Only one caller, of
// any process, gets true for a request: that makes an approval single use.
func (db *projectDB) decide(ctx context.Context, id, state string, now time.Time) (won bool, err error) {
	err = db.WithTx(ctx, func(tx *sql.Tx) error {
		const move = `UPDATE approvals SET state = ?, decided_at = ?
			WHERE id = ? AND kind = ? AND state = ? AND expires_at > ?`
		result, err := tx.ExecContext(ctx, move, state, stamp(now), id, runKind, app.StatusPending, stamp(now))
		if err != nil {
			return fmt.Errorf("decide run request %s: %w", id, err)
		}
		n, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("decide run request %s: %w", id, err)
		}
		if won = n == 1; !won {
			return nil
		}
		return store.Notify(tx, topicApprovals)
	})
	return won, err
}

// conclude records how an approved request ended.
func (db *projectDB) conclude(ctx context.Context, a approval, state, runID string) error {
	a.body.RunID = runID
	body, err := json.Marshal(a.body)
	if err != nil {
		return fmt.Errorf("encode run request: %w", err)
	}
	return db.WithTx(ctx, func(tx *sql.Tx) error {
		const put = `UPDATE approvals SET state = ?, body = ? WHERE id = ?`
		if _, err := tx.ExecContext(ctx, put, state, string(body), a.id); err != nil {
			return fmt.Errorf("save run request %s: %w", a.id, err)
		}
		return store.Notify(tx, topicApprovals)
	})
}
