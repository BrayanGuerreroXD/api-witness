package core

import (
	"context"
	"path/filepath"
	"slices"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
)

// The settings the configuration file has no place for are kept with the
// project's data.
const (
	editorKey = "setting:editor"
	themeKey  = "setting:theme"
)

var themes = []string{"system", "light", "dark"}

func (s *Service) exportsDir(p registered) (dir, source string) {
	if p.cfg.ExportsDir != "" {
		return p.cfg.ExportsDir, config.SourceProject
	}
	return s.opts.Paths.DefaultExportsDir(p.id), config.SourceDefault
}

// GetSettings returns the settings of a project.
func (s *Service) GetSettings(ctx context.Context, req app.ProjectRequest) (app.SettingsView, error) {
	var none app.SettingsView
	p, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	cfg, err := s.config()
	if err != nil {
		return none, err
	}
	folder, err := s.folder(p)
	if err != nil {
		return none, err
	}
	editor, err := meta(ctx, db.DB, editorKey)
	if err != nil {
		return none, wrap(err)
	}
	theme, err := meta(ctx, db.DB, themeKey)
	if err != nil {
		return none, wrap(err)
	}
	if theme == "" {
		theme = themes[0]
	}
	exports, _ := s.exportsDir(p)
	return app.SettingsView{
		ScenarioFolder: folder, ExportsDir: exports, Exclude: p.cfg.Exclude,
		Environments:   environmentViews(p.cfg),
		HistoryMaxRuns: cfg.History.Runs, HistoryMaxDays: cfg.History.Days,
		AgentTimeoutSeconds: int(cfg.Agents.Timeout / time.Second),
		AgentBilling:        cfg.Agents.Billing,
		Editor:              editor, Theme: theme,
	}, nil
}

func positive(name string, value *int) error {
	if value != nil && *value <= 0 {
		return invalid(name+" must be greater than zero", "give a positive number")
	}
	return nil
}

// UpdateSettings changes the fields that are set.
func (s *Service) UpdateSettings(ctx context.Context, req app.UpdateSettingsRequest) (app.SettingsView, error) {
	var none app.SettingsView
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	for _, check := range []error{
		positive("history_max_runs", req.HistoryMaxRuns), positive("history_max_days", req.HistoryMaxDays),
		positive("agent_timeout_seconds", req.AgentTimeoutSeconds),
	} {
		if check != nil {
			return none, check
		}
	}
	if req.Theme != nil && !slices.Contains(themes, *req.Theme) {
		return none, invalid("unknown theme", "choose system, light or dark")
	}
	if b := req.AgentBilling; b != nil && *b != config.BillingSubscription && *b != config.BillingAny {
		return none, invalid("unknown billing", "choose subscription or any")
	}
	exports := ""
	if req.ExportsDir != nil && *req.ExportsDir != "" {
		if exports, err = filepath.Abs(*req.ExportsDir); err != nil {
			return none, wrap(err)
		}
	}
	err = s.change(req.ProjectID, func(cfg *config.Config, p *config.Project) {
		if req.ExportsDir != nil {
			p.ExportsDir = exports
		}
		if req.Exclude != nil {
			p.Exclude = *req.Exclude
		}
		if req.HistoryMaxRuns != nil {
			cfg.History.Runs = *req.HistoryMaxRuns
		}
		if req.HistoryMaxDays != nil {
			cfg.History.Days = *req.HistoryMaxDays
		}
		if req.AgentTimeoutSeconds != nil {
			cfg.Agents.Timeout = time.Duration(*req.AgentTimeoutSeconds) * time.Second
		}
		if req.AgentBilling != nil {
			cfg.Agents.Billing = *req.AgentBilling
		}
	})
	if err != nil {
		return none, err
	}
	for key, value := range map[string]*string{editorKey: req.Editor, themeKey: req.Theme} {
		if value != nil {
			if err := setMeta(ctx, db.DB, key, *value, ""); err != nil {
				return none, wrap(err)
			}
		}
	}
	if err := s.notify(ctx, req.ProjectID, topicSettings); err != nil {
		return none, err
	}
	return s.GetSettings(ctx, app.ProjectRequest{ProjectID: req.ProjectID})
}

// change updates the configuration of a registered project.
func (s *Service) change(id string, apply func(*config.Config, *config.Project)) error {
	return wrap(config.Update(s.opts.Paths.ConfigFile, func(cfg *config.Config) error {
		p, ok := cfg.Projects[id]
		if !ok {
			return failure(app.CodeProjectNotFound, "the project was removed", "analyse it again")
		}
		apply(cfg, &p)
		cfg.Projects[id] = p
		return nil
	}))
}
