package core

import (
	"context"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
)

// The names of the settings.
const (
	keyScenariosDir = "scenarios-dir"
	keyExportsDir   = "exports-dir"
	keyHistoryRuns  = "history-max-runs"
	keyHistoryDays  = "history-max-days"
	keyAgentTimeout = "agent-timeout"
	keyBilling      = "agents.billing"
)

var configKeys = []string{keyScenariosDir, keyExportsDir, keyHistoryRuns, keyHistoryDays, keyAgentTimeout, keyBilling}

// sourceConfig is the source of a value that differs from the default and is
// shared by all projects.
const sourceConfig = "config"

func unknownKey(key string) error {
	return invalid("unknown setting "+strconv.Quote(key), "use one of "+strings.Join(configKeys, ", "))
}

func shared(key string, value, fallback any, text string) app.ConfigEntry {
	source := sourceConfig
	if value == fallback {
		source = config.SourceDefault
	}
	return app.ConfigEntry{Key: key, Value: text, Source: source}
}

// GetConfig returns one setting and where its value comes from.
func (s *Service) GetConfig(ctx context.Context, req app.ConfigRequest) (app.ConfigEntry, error) {
	var none app.ConfigEntry
	if err := ctx.Err(); err != nil {
		return none, wrap(err)
	}
	if !slices.Contains(configKeys, req.Key) {
		return none, unknownKey(req.Key)
	}
	p, err := s.project(req.ProjectID)
	if err != nil {
		return none, err
	}
	cfg, err := s.config()
	if err != nil {
		return none, err
	}
	switch req.Key {
	case keyScenariosDir:
		dir, source, err := s.scenarioDir(p)
		return app.ConfigEntry{Key: req.Key, Value: dir, Source: source}, err
	case keyExportsDir:
		dir, source := s.exportsDir(p)
		return app.ConfigEntry{Key: req.Key, Value: dir, Source: source}, nil
	case keyHistoryRuns:
		return shared(req.Key, cfg.History.Runs, config.DefaultHistoryRuns, strconv.Itoa(cfg.History.Runs)), nil
	case keyHistoryDays:
		return shared(req.Key, cfg.History.Days, config.DefaultHistoryDays, strconv.Itoa(cfg.History.Days)), nil
	case keyBilling:
		return shared(req.Key, cfg.Agents.Billing, config.BillingSubscription, cfg.Agents.Billing), nil
	default:
		return shared(req.Key, cfg.Agents.Timeout, config.DefaultAgentTimeout, cfg.Agents.Timeout.String()), nil
	}
}

// ListConfig returns every setting.
func (s *Service) ListConfig(ctx context.Context, req app.ProjectRequest) ([]app.ConfigEntry, error) {
	var out []app.ConfigEntry
	for _, key := range configKeys {
		entry, err := s.GetConfig(ctx, app.ConfigRequest{ProjectID: req.ProjectID, Key: key})
		if err != nil {
			return nil, err
		}
		out = append(out, entry)
	}
	return out, nil
}

// SetConfig changes one setting.
func (s *Service) SetConfig(ctx context.Context, req app.SetConfigRequest) (app.ConfigEntry, error) {
	var none app.ConfigEntry
	get := app.ConfigRequest{ProjectID: req.ProjectID, Key: req.Key}
	if !slices.Contains(configKeys, req.Key) {
		return none, unknownKey(req.Key)
	}
	if req.Value == "" {
		return none, invalid("no value given", "give the new value of "+req.Key)
	}
	update := app.UpdateSettingsRequest{ProjectID: req.ProjectID}
	switch req.Key {
	case keyScenariosDir:
		_, err := s.SetScenarioFolder(ctx, app.SetScenarioFolderRequest{
			ProjectID: req.ProjectID, Dir: req.Value, Existing: req.Existing,
		})
		if err != nil {
			return none, err
		}
		return s.GetConfig(ctx, get)
	case keyExportsDir:
		dir, err := filepath.Abs(req.Value)
		if err != nil {
			return none, wrap(err)
		}
		update.ExportsDir = &dir
	case keyAgentTimeout:
		seconds, err := strconv.Atoi(req.Value)
		if duration, parseErr := time.ParseDuration(req.Value); parseErr == nil {
			seconds, err = int(duration/time.Second), nil
		}
		if err != nil {
			return none, invalid("not a duration", "give a value such as 5m or 300 (seconds)")
		}
		update.AgentTimeoutSeconds = &seconds
	case keyBilling:
		update.AgentBilling = &req.Value
	default:
		n, err := strconv.Atoi(req.Value)
		if err != nil {
			return none, invalid("not a number", "give a positive number")
		}
		if req.Key == keyHistoryRuns {
			update.HistoryMaxRuns = &n
		} else {
			update.HistoryMaxDays = &n
		}
	}
	if _, err := s.UpdateSettings(ctx, update); err != nil {
		return none, err
	}
	return s.GetConfig(ctx, get)
}
