package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// sourceEnvironment is how a folder chosen by the environment is reported.
const sourceEnvironment = "environment"

// scenarioDir is the folder in use and the rule that selected it (SC-6, SC-10).
func (s *Service) scenarioDir(p registered) (dir, source string, err error) {
	dir, source = config.ResolveScenariosDir(s.opts.ScenariosDirFlag, s.opts.Getenv(config.EnvScenariosDir),
		p.cfg.ScenariosDir, s.opts.Paths.DefaultScenariosDir(p.id))
	if source == config.SourceEnv {
		source = sourceEnvironment
	}
	dir, err = filepath.Abs(dir)
	return dir, source, wrap(err)
}

func (s *Service) folder(p registered) (app.ScenarioFolder, error) {
	dir, source, err := s.scenarioDir(p)
	if err != nil {
		return app.ScenarioFolder{}, err
	}
	files, err := scenario.CountFiles(dir)
	if err != nil {
		return app.ScenarioFolder{}, wrap(err)
	}
	return app.ScenarioFolder{Dir: dir, Source: source, Files: files}, nil
}

// GetScenarioFolder returns the folder in use and why.
func (s *Service) GetScenarioFolder(ctx context.Context, req app.ProjectRequest) (app.ScenarioFolder, error) {
	if err := ctx.Err(); err != nil {
		return app.ScenarioFolder{}, wrap(err)
	}
	p, err := s.project(req.ProjectID)
	if err != nil {
		return app.ScenarioFolder{}, err
	}
	return s.folder(p)
}

// SetScenarioFolder changes the folder of a project, moving or keeping the
// files of the previous one (SC-7, SC-8).
func (s *Service) SetScenarioFolder(ctx context.Context, req app.SetScenarioFolderRequest) (app.ScenarioFolder, error) {
	var none app.ScenarioFolder
	if _, err := s.project(req.ProjectID); err != nil {
		return none, err
	}
	if req.Dir == "" {
		return none, invalid("no folder given", "give the new scenario folder")
	}
	to, err := filepath.Abs(req.Dir)
	if err != nil {
		return none, wrap(err)
	}
	if info, err := os.Stat(to); err == nil && !info.IsDir() {
		return none, invalid(to+" is not a folder", "give a folder")
	}
	var from string
	var moved []string
	// Moving under the configuration lock keeps two changes from interleaving.
	err = config.Update(s.opts.Paths.ConfigFile, func(cfg *config.Config) error {
		p := cfg.Projects[req.ProjectID]
		from = s.configuredDir(req.ProjectID, p)
		if moved, err = scenario.ChangeFolder(ctx, from, to, req.Existing); err != nil {
			return err
		}
		p.ScenariosDir = to
		cfg.Projects[req.ProjectID] = p
		return nil
	})
	if err != nil {
		if len(moved) > 0 {
			_, back := scenario.ChangeFolder(context.WithoutCancel(ctx), to, from, scenario.FolderMove)
			err = errors.Join(err, back)
		}
		return none, wrap(err)
	}
	if err := s.notify(ctx, req.ProjectID, topicSettings); err != nil {
		return none, err
	}
	return s.GetScenarioFolder(ctx, app.ProjectRequest{ProjectID: req.ProjectID})
}
