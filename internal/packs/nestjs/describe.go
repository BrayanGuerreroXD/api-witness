package nestjs

import "github.com/BrayanGuerreroXD/api-witness/internal/knowledge"

// applied lists what a decorator such as @UseGuards adds to a route: first on
// the controller, then on the handler.
func (a *analysis) applied(r route, name string) []component {
	var out []component
	add := func(file, symbol string, list decorators) {
		for _, d := range list {
			if d.name == name && d.module == "@nestjs/common" {
				out = append(out, a.components(file, d.args, nil, a.ref(file, d.node, symbol))...)
			}
		}
	}
	add(r.controller.class.file, r.controller.class.name, r.controller.decorators)
	add(r.method.owner.file, r.method.symbol(), r.decorators)
	return out
}

// describe reads the guards, parameters, calls, outcomes and response of one
// operation.
func (a *analysis) describe(r route, id, path string) {
	a.guards(r, id)
	in := a.params(r, id, path)
	w := a.newWalk(id)
	w.method(r.method, r.controller.class, 0, false, knowledge.SourceRef{})
	w.finish()
	a.outcomes(r, id, in, w)
}
