package services

import (
	"context"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// SettingsService is what the Settings binding needs of the core.
type SettingsService interface {
	app.Settings
	ListAgents(ctx context.Context) ([]app.AgentStatus, error)
}

// Settings binds app.Settings and the status of the agents.
type Settings struct {
	service SettingsService
}

// NewSettings returns the binding.
func NewSettings(service SettingsService) *Settings {
	return &Settings{service: service}
}

// GetSettings returns the settings of a project.
func (s *Settings) GetSettings(ctx context.Context, req app.ProjectRequest) (app.SettingsView, error) {
	return s.service.GetSettings(ctx, req)
}

// UpdateSettings changes the fields that are set.
func (s *Settings) UpdateSettings(ctx context.Context, req app.UpdateSettingsRequest) (app.SettingsView, error) {
	return s.service.UpdateSettings(ctx, req)
}

// ListEnvironments returns the environments.
func (s *Settings) ListEnvironments(ctx context.Context, req app.ProjectRequest) ([]app.EnvironmentView, error) {
	return s.service.ListEnvironments(ctx, req)
}

// SaveEnvironment adds or replaces an environment.
func (s *Settings) SaveEnvironment(ctx context.Context, req app.SaveEnvironmentRequest) (app.EnvironmentView, error) {
	return s.service.SaveEnvironment(ctx, req)
}

// RemoveEnvironment removes an environment.
func (s *Settings) RemoveEnvironment(ctx context.Context, req app.EnvironmentRequest) error {
	return s.service.RemoveEnvironment(ctx, req)
}

// SetSecret stores a secret. Nothing reads it back.
func (s *Settings) SetSecret(ctx context.Context, req app.SetSecretRequest) error {
	return s.service.SetSecret(ctx, req)
}

// AgentConfig shows, and with Write adds, what connects an agent to the MCP
// server of the project. The window asks before it sets Write.
func (s *Settings) AgentConfig(ctx context.Context, req app.AgentConfigRequest) (app.AgentConfigView, error) {
	return s.service.AgentConfig(ctx, req)
}

// ListAgents says which agents can be launched.
func (s *Settings) ListAgents(ctx context.Context) ([]app.AgentStatus, error) {
	return s.service.ListAgents(ctx)
}
