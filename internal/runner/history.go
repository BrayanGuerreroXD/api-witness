package runner

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

const (
	// timeText has a fixed width, so that times sort as text.
	timeText = "2006-01-02T15:04:05.000000000Z"
	// historyTopic is the change topic written with every change of history.
	historyTopic = "runs"
)

// ErrRunNotFound says that no stored run has the id.
var ErrRunNotFound = errors.New("run not found")

// History keeps the runs of one project (RN-13 to RN-15). Only a Runner writes
// to it, and only after masking.
type History struct {
	db     *store.DB
	limits config.History
}

// NewHistory returns the history kept in db. Limits left at zero take the
// defaults.
func NewHistory(db *store.DB, limits config.History) *History {
	if limits.Runs <= 0 {
		limits.Runs = config.DefaultHistoryRuns
	}
	if limits.Days <= 0 {
		limits.Days = config.DefaultHistoryDays
	}
	return &History{db: db, limits: limits}
}

// save stores a masked run and drops what is beyond the limits.
func (h *History) save(ctx context.Context, run Run, now time.Time) error {
	body, err := json.Marshal(run)
	if err != nil {
		return fmt.Errorf("encode run %s: %w", run.ID, err)
	}
	cutoff := now.UTC().AddDate(0, 0, -h.limits.Days).Format(timeText)
	err = h.db.WithTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO runs
			(id, scenario_id, scenario_hash, environment, state, started_at, finished_at, body)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			run.ID, run.ScenarioID, run.ScenarioHash, run.Environment, string(run.State),
			run.StartedAt.UTC().Format(timeText), run.FinishedAt.UTC().Format(timeText), string(body)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM runs WHERE started_at < ?`, cutoff); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM runs WHERE scenario_id = ? AND id NOT IN
			(SELECT id FROM runs WHERE scenario_id = ? ORDER BY started_at DESC, rowid DESC LIMIT ?)`,
			run.ScenarioID, run.ScenarioID, h.limits.Runs); err != nil {
			return err
		}
		return store.Notify(tx, historyTopic)
	})
	if err != nil {
		return fmt.Errorf("save run %s: %w", run.ID, err)
	}
	return nil
}

// Get returns one stored run.
func (h *History) Get(ctx context.Context, id string) (Run, error) {
	var body string
	err := h.db.SQL().QueryRowContext(ctx, `SELECT body FROM runs WHERE id = ?`, id).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return Run{}, fmt.Errorf("run %q: %w", id, ErrRunNotFound)
	}
	if err != nil {
		return Run{}, fmt.Errorf("read run %q: %w", id, err)
	}
	return decodeRun(body)
}

// List returns stored runs, newest first. An empty scenario id lists all, and
// a limit of zero or less means no limit.
func (h *History) List(ctx context.Context, scenarioID string, limit, offset int) (runs []Run, err error) {
	if limit <= 0 {
		limit = -1
	}
	rows, err := h.db.SQL().QueryContext(ctx, `SELECT body FROM runs WHERE ? = '' OR scenario_id = ?
		ORDER BY started_at DESC, rowid DESC LIMIT ? OFFSET ?`, scenarioID, scenarioID, limit, max(offset, 0))
	if err != nil {
		return nil, fmt.Errorf("list runs: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()

	for rows.Next() {
		var body string
		if err := rows.Scan(&body); err != nil {
			return nil, fmt.Errorf("read run: %w", err)
		}
		run, err := decodeRun(body)
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list runs: %w", err)
	}
	return runs, nil
}

// Delete removes the whole history of the project.
func (h *History) Delete(ctx context.Context) error {
	err := h.db.WithTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM runs`); err != nil {
			return err
		}
		return store.Notify(tx, historyTopic)
	})
	if err != nil {
		return fmt.Errorf("delete history: %w", err)
	}
	return nil
}

func decodeRun(body string) (Run, error) {
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	var run Run
	if err := decoder.Decode(&run); err != nil {
		return Run{}, fmt.Errorf("decode run: %w", err)
	}
	return run, nil
}
