package nestjs

import "github.com/BrayanGuerreroXD/api-witness/internal/knowledge"

const undecided = "This guard decides from route metadata; a route where that does not plainly require it has no auth fact."

// guards records the guards of an operation by name. What they answer is not
// read. A global or class guard that decides from route metadata is recorded
// only where a decorator plainly enables it.
func (a *analysis) guards(r route, operation string) {
	record := func(c component, evidence knowledge.Evidence) {
		if c.module == "@nestjs/throttler" || c.name == "" {
			return // limits requests; it does not say who may call
		}
		a.fact(knowledge.KindAuth, operation, c.name, knowledge.Value{Name: c.name}, evidence)
	}
	wide := func(c component) {
		enabled, at, reads := a.enabled(r, c)
		switch {
		case !reads:
			record(c, sourceEvidence(c.ref))
		case enabled:
			record(c, sourceEvidence(c.ref, at))
		default:
			a.unsupported(c.name, undecided, operation, c.ref)
		}
	}
	decorated := func(file, symbol string, list decorators, apply func(component)) {
		for _, d := range list {
			if d.name != "UseGuards" || d.module != "@nestjs/common" {
				continue
			}
			for _, c := range a.components(file, d.args, nil, a.ref(file, d.node, symbol)) {
				apply(c)
			}
		}
	}
	decorated(r.controller.class.file, r.controller.class.name, r.controller.decorators, wide)
	decorated(r.method.owner.file, r.method.symbol(), r.decorators, func(c component) { record(c, sourceEvidence(c.ref)) })
	for _, c := range append(append([]component{}, a.app.guards...), a.graph.guards...) {
		if c.opaque && c.class == nil {
			a.unsupported(c.name, "What this global guard is cannot be read.", operation, c.ref)
			continue
		}
		wide(c)
	}
}
