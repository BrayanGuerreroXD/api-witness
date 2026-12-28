package services

import (
	"context"

	"github.com/brayanguerrero/apiwitness/internal/app"
)

// AnalyzeProgressEvent is the event that carries the progress of Analyze.
const AnalyzeProgressEvent = "analyze:progress"

// AnalyzeProgress is one progress event of one analysis.
type AnalyzeProgress struct {
	// OperationID is the id the interface gave to the call of Analyze.
	OperationID string `json:"operation_id"`
	// Progress is what the core reported.
	Progress app.Progress `json:"progress"`
}

// Emitter sends an event to the interface.
type Emitter func(name string, data any)

// FolderPicker asks the person for a folder; "" means they chose none.
type FolderPicker func() (string, error)

// Projects binds app.Projects.
type Projects struct {
	service app.Projects
	emit    Emitter
	pick    FolderPicker
}

// NewProjects returns the binding. emit and pick come from the window.
func NewProjects(service app.Projects, emit Emitter, pick FolderPicker) *Projects {
	return &Projects{service: service, emit: emit, pick: pick}
}

// Analyze analyses a folder, emitting progress under operationID. Cancelling
// the call in the interface cancels ctx.
func (p *Projects) Analyze(ctx context.Context, operationID string, req app.AnalyzeRequest) (app.ProjectView, error) {
	return p.service.Analyze(ctx, req, func(progress app.Progress) {
		p.emit(AnalyzeProgressEvent, AnalyzeProgress{OperationID: operationID, Progress: progress})
	})
}

// ChooseFolder opens the native folder picker.
func (p *Projects) ChooseFolder() (string, error) {
	return p.pick()
}

// ListProjects returns the registered projects.
func (p *Projects) ListProjects(ctx context.Context, req app.PageRequest) (app.Page[app.ProjectSummary], error) {
	return p.service.ListProjects(ctx, req)
}

// ResolveProject returns the project that contains a folder.
func (p *Projects) ResolveProject(ctx context.Context, req app.ResolveProjectRequest) (app.ProjectSummary, error) {
	return p.service.ResolveProject(ctx, req)
}

// GetProject returns the overview of a project.
func (p *Projects) GetProject(ctx context.Context, req app.ProjectRequest) (app.ProjectView, error) {
	return p.service.GetProject(ctx, req)
}

// DeleteProject removes the data of a project.
func (p *Projects) DeleteProject(ctx context.Context, req app.DeleteProjectRequest) error {
	return p.service.DeleteProject(ctx, req)
}
