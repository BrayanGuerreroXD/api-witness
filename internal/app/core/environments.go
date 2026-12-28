package core

import (
	"context"
	"maps"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
)

func environmentView(name string, e config.Environment) app.EnvironmentView {
	return app.EnvironmentView{
		Name: name, BaseURL: e.BaseURL, Auth: app.AuthView(e.Auth), AllowNonLoopback: e.AllowNonLoopback,
		AllowUnattended: e.AllowUnattended, FollowRedirects: e.FollowRedirects,
		Vars: maps.Clone(e.Vars),
	}
}

func environmentViews(p config.Project) []app.EnvironmentView {
	var out []app.EnvironmentView
	for _, name := range slices.Sorted(maps.Keys(p.Environments)) {
		out = append(out, environmentView(name, p.Environments[name]))
	}
	return out
}

// ListEnvironments returns the environments ordered by name.
func (s *Service) ListEnvironments(ctx context.Context, req app.ProjectRequest) ([]app.EnvironmentView, error) {
	if err := ctx.Err(); err != nil {
		return nil, wrap(err)
	}
	p, err := s.project(req.ProjectID)
	if err != nil {
		return nil, err
	}
	return environmentViews(p.cfg), nil
}

// SaveEnvironment adds or replaces an environment. Secrets are references.
func (s *Service) SaveEnvironment(ctx context.Context, req app.SaveEnvironmentRequest) (app.EnvironmentView, error) {
	var none app.EnvironmentView
	view := req.Environment
	if view.Name == "" {
		return none, invalid("the environment has no name", "give it a name such as local")
	}
	environment := config.Environment{
		BaseURL: view.BaseURL, Auth: config.Auth(view.Auth), AllowNonLoopback: view.AllowNonLoopback,
		AllowUnattended: view.AllowUnattended, FollowRedirects: view.FollowRedirects,
		Vars: maps.Clone(view.Vars),
	}
	// The message of Validate never repeats a configured value.
	if err := environment.Validate(); err != nil {
		return none, invalid(err.Error(), "give secrets as env:NAME or keyring:name")
	}
	if _, err := s.project(req.ProjectID); err != nil {
		return none, err
	}
	err := s.change(req.ProjectID, func(_ *config.Config, p *config.Project) {
		if p.Environments == nil {
			p.Environments = map[string]config.Environment{}
		}
		p.Environments[view.Name] = environment
	})
	if err != nil {
		return none, err
	}
	if err := s.notify(ctx, req.ProjectID, topicSettings); err != nil {
		return none, err
	}
	return environmentView(view.Name, environment), nil
}

// RemoveEnvironment removes an environment.
func (s *Service) RemoveEnvironment(ctx context.Context, req app.EnvironmentRequest) error {
	p, err := s.project(req.ProjectID)
	if err != nil {
		return err
	}
	if _, ok := p.cfg.Environments[req.Name]; !ok {
		return notFound("no environment is called "+req.Name, "list the environments to see them")
	}
	err = s.change(req.ProjectID, func(_ *config.Config, p *config.Project) {
		delete(p.Environments, req.Name)
	})
	if err != nil {
		return err
	}
	return s.notify(ctx, req.ProjectID, topicSettings)
}
