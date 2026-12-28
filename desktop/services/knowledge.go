package services

import (
	"context"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// Knowledge binds app.Knowledge.
type Knowledge struct {
	service app.Knowledge
}

// NewKnowledge returns the binding.
func NewKnowledge(service app.Knowledge) *Knowledge {
	return &Knowledge{service: service}
}

// ListOperations lists the operations of a project.
func (k *Knowledge) ListOperations(ctx context.Context, req app.ListOperationsRequest) (app.Page[app.OperationSummary], error) {
	return k.service.ListOperations(ctx, req)
}

// GetOperation returns everything known about one operation.
func (k *Knowledge) GetOperation(ctx context.Context, req app.OperationRequest) (app.OperationView, error) {
	return k.service.GetOperation(ctx, req)
}

// ListGaps lists what the analysis could not resolve.
func (k *Knowledge) ListGaps(ctx context.Context, req app.ListGapsRequest) (app.Page[app.GapView], error) {
	return k.service.ListGaps(ctx, req)
}

// SearchSymbols finds declarations by name.
func (k *Knowledge) SearchSymbols(ctx context.Context, req app.SearchSymbolsRequest) (app.Page[app.SymbolView], error) {
	return k.service.SearchSymbols(ctx, req)
}

// GetSource returns a bounded, masked excerpt of a project file.
func (k *Knowledge) GetSource(ctx context.Context, req app.SourceRequest) (app.SourceView, error) {
	return k.service.GetSource(ctx, req)
}

// OpenInEditor opens a project file in the user's editor.
func (k *Knowledge) OpenInEditor(ctx context.Context, req app.OpenInEditorRequest) error {
	return k.service.OpenInEditor(ctx, req)
}

// AcceptHypothesis records that the user accepted a hypothesis.
func (k *Knowledge) AcceptHypothesis(ctx context.Context, req app.FactRequest) (app.FactView, error) {
	return k.service.AcceptHypothesis(ctx, req)
}
