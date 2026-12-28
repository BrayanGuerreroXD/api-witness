package services

import (
	"context"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// Watcher binds app.Watcher.
type Watcher struct {
	service app.Watcher
}

// NewWatcher returns the binding.
func NewWatcher(service app.Watcher) *Watcher {
	return &Watcher{service: service}
}

// Changes returns what any process changed in a project after SinceID.
func (w *Watcher) Changes(ctx context.Context, req app.ChangesRequest) (app.ChangeSet, error) {
	return w.service.Changes(ctx, req)
}
