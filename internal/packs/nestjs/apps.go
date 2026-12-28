package nestjs

import (
	"slices"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// conflict is what an application declares that another one already listed.
type conflict struct {
	app, first *application
	operations []string
}

func (app *application) name() string {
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
		message := "Application " + c.app.name() + " also declares these operations; the facts listed are those of " +
			c.first.name() + ". Analyse " + c.app.name() + " on its own."
		for _, operation := range c.operations {
			a.gap(knowledge.GapUnsupportedSyntax, c.app.name(), message, operation, c.app.source)
		}
	}
}

// unreadProject reports controllers that no application serves, and a project
// whose operations cannot be read (RD-12).
func (a *analysis) unreadProject() {
	for _, c := range a.ordered {
		if _, ok := c.decorators.find("Controller"); !ok || c.abstract || a.seen["registered "+classKey(c.file, c.node)] {
			continue
		}
		reason, message := knowledge.GapDynamicDispatch, "No module that can be read registers this controller; its routes are not listed."
		if len(a.apps) == 0 {
			message = "No call of NestFactory.create was found, so the routes of this controller are not known."
		}
		a.gap(reason, c.name, message, "", a.ref(c.file, c.node.Field("name"), c.name))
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
