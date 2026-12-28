package nestjs

import (
	"regexp"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

var publicMark = regexp.MustCompile(`(?i)public|skip|anonymous|noauth`)

// guards records the guards of an operation by name. What they answer is not
// read.
func (a *analysis) guards(r route, operation string) {
	record := func(c component, ref knowledge.SourceRef) {
		if c.module == "@nestjs/throttler" || c.name == "" {
			return // limits requests; it does not say who may call
		}
		a.fact(knowledge.KindAuth, operation, c.name, knowledge.Value{Name: c.name}, sourceEvidence(ref))
	}
	for _, c := range a.applied(r, "UseGuards") {
		record(c, c.ref)
	}
	for _, c := range append(append([]component{}, a.app.guards...), a.graph.guards...) {
		if mark, ok := a.exempted(r, c); ok {
			a.unsupported(c.name, "@"+mark+" may exempt some routes from this guard.", operation, c.ref)
			continue
		}
		record(c, c.ref)
	}
}

// exempted reports a route marked so that a global guard may let it through.
func (a *analysis) exempted(r route, guard component) (string, bool) {
	if guard.class == nil || !strings.Contains(strings.ToLower(guard.class.node.Text()), "reflector") {
		return "", false
	}
	for _, list := range []decorators{r.decorators, r.controller.decorators} {
		for _, d := range list {
			if d.module == "" && publicMark.MatchString(d.name) {
				return d.name, true
			}
		}
	}
	return "", false
}
