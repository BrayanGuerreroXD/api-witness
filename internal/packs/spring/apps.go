package spring

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// scope is what one program is made of: an application with the modules it
// depends on, or the whole project when there are not several programs.
type scope struct {
	app     *module
	start   *class           // the class that starts the application
	modules map[*module]bool // nil for every module
}

// conflict is what an application declares that another one already listed.
type conflict struct {
	module     *module
	first      *module
	operations []string
	source     knowledge.SourceRef
}

// startsApplication reports a class that is the entry point of a program.
func startsApplication(c *class) bool {
	if c.anns.has("SpringBootApplication") {
		return true
	}
	return slices.ContainsFunc(c.methods, func(m *method) bool {
		if m.name != "main" {
			return false
		}
		body := m.node.Text()
		return strings.Contains(body, "SpringApplication.run(") || strings.Contains(body, "new SpringApplicationBuilder(")
	})
}

// closure returns a module with those it depends on, directly or not.
func (a *analysis) closure(from *module) map[*module]bool {
	out := map[*module]bool{from: true}
	for queue := []*module{from}; len(queue) > 0; queue = queue[1:] {
		for _, dependency := range queue[0].dependencies {
			for _, m := range a.modules {
				if !out[m] && (m.artifact != "" && m.artifact == dependency || m.dir == dependency) {
					out[m] = true
					queue = append(queue, m)
				}
			}
		}
	}
	return out
}

// scopes splits the project by application, in order of module folder. The
// modules that no application depends on form a last scope of their own.
func (a *analysis) scopes(all []*class) []scope {
	starts := map[*module]*class{}
	var apps []*module
	for _, c := range all {
		if !startsApplication(c) {
			continue
		}
		m := a.module(c.file)
		if starts[m] == nil {
			starts[m], apps = c, append(apps, m)
		}
	}
	slices.SortFunc(apps, func(x, y *module) int { return strings.Compare(x.dir, y.dir) })
	switch len(apps) {
	case 0:
		return []scope{{}}
	case 1:
		return []scope{{app: apps[0], start: starts[apps[0]]}}
	}
	var out []scope
	used := map[*module]bool{}
	for _, app := range apps {
		s := scope{app: app, start: starts[app], modules: a.closure(app)}
		for m := range s.modules {
			used[m] = true
		}
		out = append(out, s)
	}
	rest := map[*module]bool{}
	for _, c := range all {
		if m := a.module(c.file); !used[m] && !rest[m] {
			for dependency := range a.closure(m) {
				rest[dependency] = true
			}
		}
	}
	if len(rest) > 0 {
		out = append(out, scope{modules: rest})
	}
	return out
}

func (a *analysis) inScope(file string) bool {
	return a.scope.modules == nil || a.scope.modules[a.module(file)]
}

// settingsOf is the module whose configuration applies to a controller: its
// own, or that of the application when a library module has none.
func (a *analysis) settingsOf(file string) (basePath string, source knowledge.SourceRef, wrapped bool) {
	m := a.module(file)
	basePath, source, wrapped = m.basePath, m.baseSource, m.wrapped
	if app := a.scope.app; app != nil && app != m && (a.scope.modules != nil || a.closure(app)[m]) {
		if basePath == "" {
			basePath, source = app.basePath, app.baseSource
		}
		wrapped = wrapped || app.wrapped
	}
	return basePath, source, wrapped
}

// claim reports whether an operation belongs to the program being read. The
// first program that declares it keeps it, so that two never mix.
func (a *analysis) claim(operation string, controller *class) bool {
	owner, taken := a.claimed[operation]
	if !taken {
		a.claimed[operation] = a.scopeNumber
		return true
	}
	if owner == a.scopeNumber {
		return true
	}
	m, start := a.scope.app, a.scope.start
	if m == nil {
		m, start = a.module(controller.file), controller
	}
	i := slices.IndexFunc(a.conflicts, func(c *conflict) bool { return c.module == m })
	if i < 0 {
		i = len(a.conflicts)
		a.conflicts = append(a.conflicts, &conflict{
			module: m, first: a.programs[owner], source: a.ref(start.file, start.node.Field("name"), start.short),
		})
	}
	if c := a.conflicts[i]; !slices.Contains(c.operations, operation) {
		c.operations = append(c.operations, operation)
	}
	return false
}

func moduleName(m *module) string {
	if m == nil || m.dir == "" {
		return "."
	}
	return m.dir
}

// conflictGaps reports each program whose operations were not listed.
func (a *analysis) conflictGaps() {
	for _, c := range a.conflicts {
		name := moduleName(c.module)
		message := "Module " + name + " also declares these operations; the facts listed are those of " +
			moduleName(c.first) + ". Analyse " + name + " on its own."
		for _, operation := range c.operations {
			a.gap(knowledge.GapUnsupportedSyntax, name, message, operation, c.source)
		}
	}
}
