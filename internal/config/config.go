package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/goccy/go-yaml"
)

// Version is the configuration format this build reads and writes.
const Version = 1

// Defaults for settings left out of the file.
const (
	DefaultHistoryRuns  = 50
	DefaultHistoryDays  = 30
	DefaultAgentTimeout = 5 * time.Minute
)

// The values of agents.billing: which billing an agent may be launched with.
const (
	// BillingSubscription, the default, allows a subscription sign-in only.
	BillingSubscription = "subscription"
	// BillingAny also allows billing by API use.
	BillingAny = "any"
)

// fileRetry is how long to wait for another process to release the file.
const fileRetry = 2 * time.Second

// Config is the content of the configuration file.
type Config struct {
	Version  int                `yaml:"version"`
	Projects map[string]Project `yaml:"projects,omitempty"`
	History  History            `yaml:"history"`
	Agents   Agents             `yaml:"agents"`
}

// Project is a registered API project, keyed by its id.
type Project struct {
	Name         string                 `yaml:"name"`
	Root         string                 `yaml:"root"`
	ScenariosDir string                 `yaml:"scenarios_dir,omitempty"`
	ExportsDir   string                 `yaml:"exports_dir,omitempty"`
	Exclude      []string               `yaml:"exclude,omitempty"`
	Environments map[string]Environment `yaml:"environments,omitempty"`
}

// History limits how many runs are kept per scenario, and for how long.
type History struct {
	Runs int `yaml:"runs"`
	Days int `yaml:"days"`
}

// Agents holds settings for agent processes.
type Agents struct {
	Timeout time.Duration `yaml:"timeout"`
	Billing string        `yaml:"billing"`
}

// Default returns the configuration used when there is no file.
func Default() *Config {
	cfg := &Config{Version: Version}
	cfg.applyDefaults()
	return cfg
}

func (c *Config) applyDefaults() {
	if c.History.Runs == 0 {
		c.History.Runs = DefaultHistoryRuns
	}
	if c.History.Days == 0 {
		c.History.Days = DefaultHistoryDays
	}
	if c.Agents.Timeout == 0 {
		c.Agents.Timeout = DefaultAgentTimeout
	}
	if c.Agents.Billing == "" {
		c.Agents.Billing = BillingSubscription
	}
}

// Validate checks the whole configuration.
func (c *Config) Validate() error {
	if c.Version != Version {
		return fmt.Errorf("version must be %d", Version)
	}
	if c.History.Runs < 0 || c.History.Days < 0 {
		return errors.New("history limits must not be negative")
	}
	if c.Agents.Timeout < 0 {
		return errors.New("agents timeout must not be negative")
	}
	if b := c.Agents.Billing; b != "" && b != BillingSubscription && b != BillingAny {
		return errors.New("agents billing must be " + BillingSubscription + " or " + BillingAny)
	}
	// Windows folder names ignore case, so ids must differ by more than that.
	folders := map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(c.Projects)) {
		if id != SanitizeName(id) || folders[strings.ToLower(id)] {
			return fmt.Errorf("project id %q is not a valid and unique folder name", id)
		}
		folders[strings.ToLower(id)] = true

		environments := c.Projects[id].Environments
		for _, name := range slices.Sorted(maps.Keys(environments)) {
			if err := environments[name].Validate(); err != nil {
				return fmt.Errorf("project %q environment %q: %w", id, name, err)
			}
		}
	}
	return nil
}

// Load reads and checks the configuration file. A missing or blank file gives
// the default configuration. Unknown keys are errors that name the line.
func Load(path string) (*Config, error) {
	var data []byte
	err := retryBusy(func() (err error) {
		data, err = os.ReadFile(path)
		return err
	})
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read configuration: %w", err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return Default(), nil
	}

	cfg, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("configuration %s: %w", path, err)
	}
	return cfg, nil
}

func parse(data []byte) (*Config, error) {
	cfg := &Config{}
	decoder := yaml.NewDecoder(bytes.NewReader(data), yaml.Strict())
	if err := decoder.Decode(cfg); err != nil && !errors.Is(err, io.EOF) {
		// The default message quotes the source, which may hold a secret.
		return nil, errors.New(yaml.FormatError(err, false, false))
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, errors.New("only one YAML document is allowed")
	}
	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Save checks the configuration and replaces the file in one step, so that a
// crash leaves either the old or the new content. Use Update to change a
// configuration that other processes may also change.
func Save(path string, cfg *Config) (err error) {
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("save configuration: %w", err)
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode configuration: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create configuration folder: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary configuration: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("write configuration: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("flush configuration: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close configuration: %w", err)
	}
	if err := retryBusy(func() error { return os.Rename(tmp.Name(), path) }); err != nil {
		return fmt.Errorf("replace configuration: %w", err)
	}
	return nil
}

// retryBusy repeats a file operation that Windows refuses while another process
// has the file open.
func retryBusy(operation func() error) error {
	deadline := time.Now().Add(fileRetry)
	for {
		err := operation()
		if err == nil || errors.Is(err, fs.ErrNotExist) || time.Now().After(deadline) {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
}
