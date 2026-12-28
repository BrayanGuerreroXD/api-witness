package core

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
)

// baseIDRunes leaves room for a collision suffix within a folder name.
const baseIDRunes = 90

// registered is a project as the configuration describes it now.
type registered struct {
	id  string
	cfg config.Project
}

func (r registered) summary() app.ProjectSummary {
	return app.ProjectSummary{ID: r.id, Name: r.cfg.Name, Root: r.cfg.Root}
}

func (s *Service) config() (*config.Config, error) {
	cfg, err := config.Load(s.opts.Paths.ConfigFile)
	if err != nil {
		return nil, failure(app.CodeInvalidInput, err.Error(), "correct the configuration file")
	}
	return cfg, nil
}

// project reads the registration of a project. The file is read every time, so
// that changes of other processes are seen.
func (s *Service) project(id string) (registered, error) {
	cfg, err := s.config()
	if err != nil {
		return registered{}, err
	}
	p, ok := cfg.Projects[id]
	if !ok {
		return registered{}, failure(app.CodeProjectNotFound, "no project has the id "+strconv.Quote(id),
			"run apiwitness analyze in the project folder")
	}
	return registered{id: id, cfg: p}, nil
}

// open returns a registered project and its database.
func (s *Service) open(ctx context.Context, id string) (registered, *projectDB, error) {
	if err := ctx.Err(); err != nil {
		return registered{}, nil, wrap(err)
	}
	p, err := s.project(id)
	if err != nil {
		return registered{}, nil, err
	}
	db, err := s.db(ctx, id)
	if err != nil {
		return registered{}, nil, err
	}
	return p, &projectDB{DB: db, cache: s.factsOf(id, db)}, nil
}

// sameDir reports whether two paths name one folder.
func sameDir(a, b string) bool {
	x, errA := os.Stat(a)
	y, errB := os.Stat(b)
	if errA == nil && errB == nil {
		return os.SameFile(x, y)
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// register returns the project of a folder, adding it when it is new. created
// reports whether this call added it.
func (s *Service) register(root *project.Root) (id string, created bool, err error) {
	name := filepath.Base(root.Dir())
	err = config.Update(s.opts.Paths.ConfigFile, func(cfg *config.Config) error {
		taken := map[string]bool{}
		for _, key := range slices.Sorted(maps.Keys(cfg.Projects)) {
			if sameDir(cfg.Projects[key].Root, root.Dir()) {
				id = key
				return nil
			}
			taken[strings.ToLower(key)] = true
		}
		base := config.SanitizeName(name)
		if runes := []rune(base); len(runes) > baseIDRunes {
			base = config.SanitizeName(string(runes[:baseIDRunes]))
		}
		id, created = base, true
		for n := 2; taken[strings.ToLower(id)]; n++ {
			id = base + "-" + strconv.Itoa(n)
		}
		if cfg.Projects == nil {
			cfg.Projects = map[string]config.Project{}
		}
		cfg.Projects[id] = config.Project{Name: name, Root: root.Dir()}
		return nil
	})
	if err != nil {
		return "", false, wrap(err)
	}
	return id, created, nil
}

// forget removes the registration and the data of a project.
func (s *Service) forget(id string) error {
	path, err := s.opts.Paths.ProjectDatabase(id)
	if err != nil {
		return wrap(err)
	}
	if err := s.closeDB(id); err != nil {
		return wrap(err)
	}
	if err := os.RemoveAll(filepath.Dir(path)); err != nil {
		return failure(app.CodeBusy, err.Error(), "close other ApiWitness windows and commands, and try again")
	}
	return wrap(config.Update(s.opts.Paths.ConfigFile, func(cfg *config.Config) error {
		delete(cfg.Projects, id)
		s.removeLeftovers()
		return nil
	}))
}

// ListProjects returns the registered projects ordered by id.
func (s *Service) ListProjects(ctx context.Context, req app.PageRequest) (app.Page[app.ProjectSummary], error) {
	if err := ctx.Err(); err != nil {
		return app.Page[app.ProjectSummary]{}, wrap(err)
	}
	cfg, err := s.config()
	if err != nil {
		return app.Page[app.ProjectSummary]{}, err
	}
	var all []app.ProjectSummary
	for _, id := range slices.Sorted(maps.Keys(cfg.Projects)) {
		all = append(all, registered{id, cfg.Projects[id]}.summary())
	}
	return paginate(all, req)
}

// ResolveProject returns the innermost project that contains a folder.
func (s *Service) ResolveProject(ctx context.Context, req app.ResolveProjectRequest) (app.ProjectSummary, error) {
	if err := ctx.Err(); err != nil {
		return app.ProjectSummary{}, wrap(err)
	}
	folder, err := project.NewRoot(req.Path)
	if err != nil {
		return app.ProjectSummary{}, wrap(err)
	}
	cfg, err := s.config()
	if err != nil {
		return app.ProjectSummary{}, err
	}
	for dir := folder.Dir(); ; dir = filepath.Dir(dir) {
		for _, id := range slices.Sorted(maps.Keys(cfg.Projects)) {
			if sameDir(cfg.Projects[id].Root, dir) {
				return registered{id, cfg.Projects[id]}.summary(), nil
			}
		}
		if filepath.Dir(dir) == dir {
			return app.ProjectSummary{}, failure(app.CodeProjectNotFound, "no project contains "+folder.Dir(),
				"run apiwitness analyze in the project folder")
		}
	}
}
