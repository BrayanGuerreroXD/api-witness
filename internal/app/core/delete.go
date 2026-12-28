package core

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// DeleteProject removes a project's data and registration. The source is never
// touched, and scenario files only when asked.
func (s *Service) DeleteProject(ctx context.Context, req app.DeleteProjectRequest) error {
	if err := ctx.Err(); err != nil {
		return wrap(err)
	}
	p, err := s.project(req.ProjectID)
	if err != nil {
		return err
	}
	if req.DeleteScenarios {
		if err := s.deleteScenarios(ctx, p); err != nil {
			return err
		}
	}
	if err := s.forget(p.id); err != nil {
		return err
	}
	if err := s.sweepInvestigations(); err != nil {
		return wrap(err)
	}
	// The default folders go only when nothing is left in them (SE-6).
	for _, dir := range []string{
		s.opts.Paths.DefaultScenariosDir(p.id), s.opts.Paths.DefaultExportsDir(p.id),
		filepath.Dir(s.opts.Paths.DefaultScenariosDir(p.id)),
	} {
		if err := os.Remove(dir); err != nil && !errors.Is(err, fs.ErrNotExist) && !notEmpty(dir) {
			return wrap(err)
		}
	}
	return nil
}

func notEmpty(dir string) bool {
	entries, err := os.ReadDir(dir)
	return err == nil && len(entries) > 0
}

// configuredDir is the folder of a project without the overrides of one
// process.
func (s *Service) configuredDir(id string, p config.Project) string {
	dir, _ := config.ResolveScenariosDir("", "", p.ScenariosDir, s.opts.Paths.DefaultScenariosDir(id))
	return dir
}

// deleteScenarios removes the scenario files of a project, and nothing else in
// their folder.
func (s *Service) deleteScenarios(ctx context.Context, p registered) error {
	dir := s.configuredDir(p.id, p.cfg)
	files, err := scenario.NewStore(dir).List(ctx)
	if err != nil {
		return wrap(err)
	}
	for _, f := range files {
		if err := os.Remove(f.Path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return wrap(err)
		}
	}
	// Removes the drafts folder only when it is empty.
	drafts := filepath.Join(dir, scenario.DraftsDir)
	if err := os.Remove(drafts); err != nil && !errors.Is(err, fs.ErrNotExist) && !notEmpty(drafts) {
		return wrap(err)
	}
	return nil
}
