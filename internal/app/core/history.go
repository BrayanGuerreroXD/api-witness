package core

import (
	"context"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
)

// activeRun is a run of this process that can still be cancelled.
type activeRun struct {
	cancel  context.CancelFunc
	force   chan struct{} // closed by the second cancel
	cancels int           // guarded by runsMu
}

func runKey(projectID, runID string) string { return projectID + "/" + runID }

// track registers a run. done forgets it and releases its context.
func (s *Service) track(ctx context.Context, projectID, runID string) (context.Context, *activeRun, func()) {
	ctx, cancel := context.WithCancel(ctx)
	run := &activeRun{cancel: cancel, force: make(chan struct{})}
	key := runKey(projectID, runID)
	s.runsMu.Lock()
	s.active[key] = run
	s.runsMu.Unlock()
	return ctx, run, func() {
		s.runsMu.Lock()
		delete(s.active, key)
		s.runsMu.Unlock()
		cancel()
	}
}

// CancelRun stops the current request of a run of this process and still runs
// the always steps; a second call stops those too.
func (s *Service) CancelRun(_ context.Context, req app.GetRunRequest) error {
	s.runsMu.Lock()
	defer s.runsMu.Unlock()
	run := s.active[runKey(req.ProjectID, req.RunID)]
	if run == nil {
		return notFound("no run in progress has the id "+req.RunID, "a finished run cannot be cancelled")
	}
	run.cancels++
	switch run.cancels {
	case 1:
		run.cancel()
	case 2:
		close(run.force)
	}
	return nil
}

func (s *Service) history(ctx context.Context, projectID string) (*runner.History, error) {
	_, db, err := s.open(ctx, projectID)
	if err != nil {
		return nil, err
	}
	cfg, err := s.config()
	if err != nil {
		return nil, err
	}
	return runner.NewHistory(db.DB, cfg.History), nil
}

// GetRun returns a stored run, or says that it is still running. The id of a
// run request gives the state of the request, and its run once finished.
func (s *Service) GetRun(ctx context.Context, req app.GetRunRequest) (app.RunView, error) {
	var none app.RunView
	if strings.HasPrefix(req.RunID, approvalPrefix) {
		return s.requestedRun(ctx, req.ProjectID, req.RunID)
	}
	history, err := s.history(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	s.runsMu.Lock()
	_, running := s.active[runKey(req.ProjectID, req.RunID)]
	s.runsMu.Unlock()
	if running {
		return app.RunView{Status: app.StatusRunning}, nil
	}
	run, err := history.Get(ctx, req.RunID)
	if err != nil {
		return none, wrap(err)
	}
	return app.RunView{Status: app.StatusFinished, Run: &run}, nil
}

func runSummary(run runner.Run) app.RunSummary {
	out := app.RunSummary{
		ID: run.ID, ScenarioID: run.ScenarioID, Environment: run.Environment, State: run.State,
		StartedAt: run.StartedAt, FinishedAt: run.FinishedAt,
	}
	for _, step := range run.Steps {
		if out.Steps == nil {
			out.Steps = map[app.StepState]int{}
		}
		out.Steps[step.State]++
	}
	return out
}

func runSummaries(ctx context.Context, history *runner.History, scenarioID string, limit int) ([]app.RunSummary, error) {
	runs, err := history.List(ctx, scenarioID, limit, 0)
	if err != nil {
		return nil, wrap(err)
	}
	var out []app.RunSummary
	for _, run := range runs {
		out = append(out, runSummary(run))
	}
	return out, nil
}

// ListRuns lists the history, newest first.
func (s *Service) ListRuns(ctx context.Context, req app.ListRunsRequest) (app.Page[app.RunSummary], error) {
	var none app.Page[app.RunSummary]
	history, err := s.history(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	all, err := runSummaries(ctx, history, req.ScenarioID, 0)
	if err != nil {
		return none, err
	}
	return paginate(all, req.PageRequest)
}

// DeleteHistory removes every stored run of a project.
func (s *Service) DeleteHistory(ctx context.Context, req app.ProjectRequest) error {
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return err
	}
	if err := runner.NewHistory(db.DB, config.History{}).Delete(ctx); err != nil {
		return wrap(err)
	}
	// Deleted means gone: also from free pages, the log and backups.
	return wrap(db.Purge(ctx))
}
