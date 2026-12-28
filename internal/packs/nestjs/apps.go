package nestjs

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// conflict is what an application declares that another one already listed.
type conflict struct {
	app, first *application
	operations []string
}

func (a *analysis) appName(app *application) string {
	if slices.ContainsFunc(a.apps, func(o *application) bool { return o != app && o.dir == app.dir }) {
		return strings.TrimSuffix(app.file, ".ts")
	}
	if app.dir == "" {
		return "."
	}
	return app.dir
}

// claim reports whether an operation belongs to the application being read.
// The first one that declares it keeps it, so that two never mix (RD-16).
func (a *analysis) claim(operation string) bool {
	owner, taken := a.claimed[operation]
	if !taken {
		a.claimed[operation] = a.number
		return true
	}
	if owner == a.number {
		return true
	}
	i := slices.IndexFunc(a.conflicts, func(c *conflict) bool { return c.app == a.app })
	if i < 0 {
		i = len(a.conflicts)
		a.conflicts = append(a.conflicts, &conflict{app: a.app, first: a.apps[owner]})
	}
	if c := a.conflicts[i]; !slices.Contains(c.operations, operation) {
		c.operations = append(c.operations, operation)
	}
	return false
}

func (a *analysis) conflictGaps() {
	for _, c := range a.conflicts {
		message := "Application " + a.appName(c.app) + " also declares these operations; the facts listed are those of " +
			a.appName(c.first) + ". Analyse " + a.appName(c.app) + " on its own."
		for _, operation := range c.operations {
			a.gap(knowledge.GapUnsupportedSyntax, a.appName(c.app), message, operation, c.app.source)
		}
	}
}

// unreadProject reports controllers that no application serves, and a project
// whose operations cannot be read (RD-12).
func (a *analysis) unreadProject() {
	var lost []*class
	for _, c := range a.ordered {
		if _, ok := c.decorators.find("Controller"); ok && !c.abstract && !a.seen["registered "+classKey(c.file, c.node)] {
			lost = append(lost, c)
		}
	}
	message := "No module that can be read registers these controllers; their routes are not listed."
	if len(a.apps) == 0 {
		message = "No call of NestFactory.create was found, so the routes of these controllers are not known."
	}
	var refs []knowledge.SourceRef
	for _, c := range lost {
		refs = append(refs, a.ref(c.file, c.node.Field("name"), c.name))
	}
	switch {
	case len(lost) == 1:
		a.gap(knowledge.GapDynamicDispatch, lost[0].name, message, "", refs[0])
	case len(lost) > 1:
		a.gap(knowledge.GapDynamicDispatch, "controllers", message, "", refs[0], refs...)
	}
	if len(a.claimed) > 0 || len(a.gapKeys) > 0 {
		return
	}
	for _, f := range a.frameworks {
		symbol := framework
		if f.Module != "" {
			symbol += ":" + f.Module
		}
		a.unsupported(symbol, "No operation of this project could be read.", "", f.Evidence)
	}
}
