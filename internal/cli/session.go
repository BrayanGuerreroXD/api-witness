package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// open returns the service, opening it on first use.
func (s *session) open() (app.Service, error) {
	if s.service != nil {
		return s.service, nil
	}
	if s.opts.Open == nil {
		return nil, app.Error{Code: app.CodeInternal, Message: "no service is configured"}
	}
	options := OpenOptions{}
	if s.scenariosDir != "" {
		options.ScenariosDir = s.abs(s.scenariosDir)
	}
	service, release, err := s.opts.Open(options)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	s.service, s.release = service, release
	return service, nil
}

// abs makes a path typed by the user absolute, starting at the current folder.
func (s *session) abs(path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(s.opts.Dir, path)
}

// resolve returns the service and the project that --project names.
func (s *session) resolve(ctx context.Context) (app.Service, app.ProjectSummary, error) {
	service, err := s.open()
	if err != nil {
		return nil, app.ProjectSummary{}, err
	}
	project, err := s.findProject(ctx, service)
	return service, project, err
}

func (s *session) findProject(ctx context.Context, service app.Service) (app.ProjectSummary, error) {
	name := s.project
	byPath := func(path string) (app.ProjectSummary, error) {
		return service.ResolveProject(ctx, app.ResolveProjectRequest{Path: s.abs(path)})
	}
	switch {
	case name == "":
		return byPath(".")
	case strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\`) || filepath.IsAbs(name):
		return byPath(name)
	}
	view, err := service.GetProject(ctx, app.ProjectRequest{ProjectID: name})
	if err == nil {
		return view.ProjectSummary, nil
	}
	// A plain name may still be a folder below the current one.
	missing := errors.Is(err, app.Error{Code: app.CodeProjectNotFound}) || errors.Is(err, app.Error{Code: app.CodeNotFound})
	if info, statErr := os.Stat(s.abs(name)); missing && statErr == nil && info.IsDir() {
		return byPath(name)
	}
	return app.ProjectSummary{}, err
}

// all reads every page of a list.
func all[T any](fetch func(app.PageRequest) (app.Page[T], error)) ([]T, int, error) {
	items := []T{}
	request := app.PageRequest{}
	for {
		page, err := fetch(request)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, page.Items...)
		if page.NextCursor == "" || page.NextCursor == request.Cursor {
			return items, max(page.Total, len(items)), nil
		}
		request.Cursor = page.NextCursor
	}
}
