package services

import (
	"context"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// RunProgressEvent is the event that carries the progress of a run.
const RunProgressEvent = "run:progress"

// RunProgress is one progress event of one run. The id in Progress is the run
// id that CancelRun takes.
type RunProgress struct {
	// OperationID is the id the interface gave to the call that runs.
	OperationID string `json:"operation_id"`
	// Progress is what the core reported.
	Progress app.Progress `json:"progress"`
}

// RunService is what the Runs binding needs of the core.
type RunService interface {
	app.Runs
	app.Approvals
	app.Exports
}

// Runs binds app.Runs, the decisions of app.Approvals and app.Exports. A
// person decides here; agents have no way to these methods.
type Runs struct {
	service RunService
	emit    Emitter
}

// NewRuns returns the binding.
func NewRuns(service RunService, emit Emitter) *Runs {
	return &Runs{service: service, emit: emit}
}

func (r *Runs) progress(operationID string) app.ProgressFunc {
	return func(progress app.Progress) {
		r.emit(RunProgressEvent, RunProgress{OperationID: operationID, Progress: progress})
	}
}

// PlanRun returns what a run would send, without sending anything.
func (r *Runs) PlanRun(ctx context.Context, req app.PlanRunRequest) (app.RunPlan, error) {
	req.Standalone = nil
	return r.service.PlanRun(ctx, req)
}

// Run executes a scenario the person confirmed.
func (r *Runs) Run(ctx context.Context, operationID string, req app.RunRequest) (app.RunView, error) {
	req.Standalone, req.Unattended = nil, false
	return r.service.Run(ctx, req, r.progress(operationID))
}

// CancelRun stops a run; a second call also stops the always steps.
func (r *Runs) CancelRun(ctx context.Context, req app.GetRunRequest) error {
	return r.service.CancelRun(ctx, req)
}

// GetRun returns a stored run.
func (r *Runs) GetRun(ctx context.Context, req app.GetRunRequest) (app.RunView, error) {
	return r.service.GetRun(ctx, req)
}

// ListRuns lists the history.
func (r *Runs) ListRuns(ctx context.Context, req app.ListRunsRequest) (app.Page[app.RunSummary], error) {
	return r.service.ListRuns(ctx, req)
}

// DeleteHistory removes every stored run of a project.
func (r *Runs) DeleteHistory(ctx context.Context, req app.ProjectRequest) error {
	return r.service.DeleteHistory(ctx, req)
}

// ListApprovals lists run requests of agents.
func (r *Runs) ListApprovals(ctx context.Context, req app.ListApprovalsRequest) (app.Page[app.ApprovalView], error) {
	return r.service.ListApprovals(ctx, req)
}

// ApproveRun approves a request and performs its single run.
func (r *Runs) ApproveRun(ctx context.Context, operationID string, req app.DecisionRequest) (app.RunView, error) {
	return r.service.ApproveRun(ctx, req, r.progress(operationID))
}

// RejectRun rejects a request.
func (r *Runs) RejectRun(ctx context.Context, req app.DecisionRequest) error {
	return r.service.RejectRun(ctx, req)
}

// ExportPostman writes a scenario as a Postman collection.
func (r *Runs) ExportPostman(ctx context.Context, req app.ExportRequest) (app.ExportResult, error) {
	return r.service.ExportPostman(ctx, req)
}
