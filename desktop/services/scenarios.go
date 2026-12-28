package services

import (
	"context"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// Scenarios binds app.Scenarios.
type Scenarios struct {
	service app.Scenarios
}

// NewScenarios returns the binding.
func NewScenarios(service app.Scenarios) *Scenarios {
	return &Scenarios{service: service}
}

// ListScenarios lists scenarios and drafts.
func (s *Scenarios) ListScenarios(ctx context.Context, req app.ListScenariosRequest) (app.Page[app.ScenarioSummary], error) {
	return s.service.ListScenarios(ctx, req)
}

// GetScenario returns a file with its validation.
func (s *Scenarios) GetScenario(ctx context.Context, req app.ScenarioRequest) (app.ScenarioView, error) {
	return s.service.GetScenario(ctx, req)
}

// NewScenario returns an unsaved starting point.
func (s *Scenarios) NewScenario(ctx context.Context, req app.NewScenarioRequest) (app.ScenarioView, error) {
	return s.service.NewScenario(ctx, req)
}

// ValidateScenario validates content or a stored scenario.
func (s *Scenarios) ValidateScenario(ctx context.Context, req app.ValidateScenarioRequest) (app.ValidationReport, error) {
	return s.service.ValidateScenario(ctx, req)
}

// SaveScenario writes a scenario file.
func (s *Scenarios) SaveScenario(ctx context.Context, req app.SaveScenarioRequest) (app.ScenarioView, error) {
	return s.service.SaveScenario(ctx, req)
}

// ApproveDraft approves the content the person read.
func (s *Scenarios) ApproveDraft(ctx context.Context, req app.ApproveDraftRequest) (app.ScenarioView, error) {
	return s.service.ApproveDraft(ctx, req)
}

// RejectDraft removes a draft.
func (s *Scenarios) RejectDraft(ctx context.Context, req app.ScenarioRequest) error {
	return s.service.RejectDraft(ctx, req)
}

// GetScenarioFolder returns the folder in use and why.
func (s *Scenarios) GetScenarioFolder(ctx context.Context, req app.ProjectRequest) (app.ScenarioFolder, error) {
	return s.service.GetScenarioFolder(ctx, req)
}

// SetScenarioFolder changes the scenario folder.
func (s *Scenarios) SetScenarioFolder(ctx context.Context, req app.SetScenarioFolderRequest) (app.ScenarioFolder, error) {
	return s.service.SetScenarioFolder(ctx, req)
}
