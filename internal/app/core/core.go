// Package core is the real app.Service: projects, knowledge, scenarios and
// settings, built on the reader, the packs, the stores and the configuration.
// runs and exports. Use cases of later milestones keep the not_implemented answer.
package core

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/agents"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

// Options configures a Service. Only Paths is required.
type Options struct {
	Paths config.Paths
	// Registry holds the framework packs; nil means DefaultRegistry.
	Registry *packs.Registry
	// ScenariosDirFlag is the --scenarios-dir value of the command line.
	ScenariosDirFlag string
	// Getenv reads the environment; nil means os.Getenv.
	Getenv func(string) string
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// Mask hides secrets in source excerpts; nil uses internal/redact.
	Mask func(string) string
	// Keyring holds secrets; nil means the keyring of the system.
	Keyring config.Keyring
	// Lookup and Dial replace how runs resolve names and connect; nil means
	// the network of the system.
	Lookup runner.HostLookup
	Dial   runner.DialFunc
	// Agents are the agents that can investigate; nil means the shipped ones.
	Agents []agents.Adapter
	// ServerPath is the apiwitness program agents start; empty finds it.
	ServerPath string
}

// Service implements app.Service. It is safe for concurrent use. Call Close
// when done.
type Service struct {
	app.Unimplemented

	opts Options

	mu    sync.Mutex // guards dbs and facts
	dbs   map[string]*store.DB
	facts map[string]*factCache

	// indexMu serialises every use of the parse caches: cached trees must be
	// used by one goroutine at a time.
	indexMu sync.Mutex
	caches  map[string]*reader.MemoryCache

	attempts investigate.Attempts // rejected traces of this process (IN-9)

	list listCache

	runsMu sync.Mutex // guards active
	active map[string]*activeRun
}

var _ app.Service = (*Service)(nil)

// New returns a service over the data at opts.Paths.
func New(opts Options) (*Service, error) {
	if opts.Paths.ConfigFile == "" || opts.Paths.DataDir == "" || opts.Paths.UserRoot == "" {
		return nil, invalid("the data locations are not set", "use config.DefaultPaths")
	}
	if opts.Registry == nil {
		registry, err := DefaultRegistry()
		if err != nil {
			return nil, wrap(err)
		}
		opts.Registry = registry
	}
	if opts.Getenv == nil {
		opts.Getenv = os.Getenv
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Mask == nil {
		opts.Mask = maskSource
	}
	if opts.Agents == nil {
		opts.Agents = agents.Default()
	}
	if opts.Keyring == nil {
		opts.Keyring = config.SystemKeyring{}
	}
	return &Service{
		opts: opts, dbs: map[string]*store.DB{}, facts: map[string]*factCache{}, caches: map[string]*reader.MemoryCache{},
		active: map[string]*activeRun{},
	}, nil
}

// Close closes every database the service opened.
func (s *Service) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var errs []error
	for _, db := range s.dbs {
		errs = append(errs, db.Close())
	}
	clear(s.dbs)
	return errors.Join(errs...)
}

// db returns the database of a project, opening it on first use.
func (s *Service) db(ctx context.Context, id string) (*store.DB, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if db, ok := s.dbs[id]; ok {
		return db, nil
	}
	path, err := s.opts.Paths.ProjectDatabase(id)
	if err != nil {
		return nil, wrap(err)
	}
	db, err := store.Open(ctx, path)
	if err != nil {
		return nil, wrap(err)
	}
	s.dbs[id] = db
	return db, nil
}

// closeDB forgets and closes the database of a project.
func (s *Service) closeDB(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	db, ok := s.dbs[id]
	if !ok {
		return nil
	}
	delete(s.dbs, id)
	delete(s.facts, id)
	return db.Close()
}

// cache returns the parse cache of a project. The caller holds indexMu.
func (s *Service) cache(id string) *reader.MemoryCache {
	if s.caches[id] == nil {
		s.caches[id] = reader.NewMemoryCache()
	}
	return s.caches[id]
}
