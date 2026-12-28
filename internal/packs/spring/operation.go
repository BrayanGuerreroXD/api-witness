package spring

import (
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

var methodSecurity = []string{"PreAuthorize", "PostAuthorize", "Secured", "RolesAllowed"}

// operation reads the parameters, calls, outcomes and response of one
// operation.
func (a *analysis) operation(e endpoint, id string, mapping knowledge.SourceRef, mod *module) {
	m := e.method
	symbol := m.symbol()
	for _, anns := range []annotations{m.anns, e.controller.anns} {
		if an, ok := anns.find(methodSecurity...); ok {
			a.unsupported(symbol, "What @"+an.name+" requires is not read.", id, a.ref(m.owner.file, m.node.Field("name"), symbol))
		}
	}
	request := a.params(e, id)
	a.methodValidation(e.controller, m, id)
	w := a.newWalk(id)
	w.method(e.controller, m, 0, nil)
	w.finish()

	rest := a.stereotyped(e.controller, "RestController") || e.controller.anns.has("ResponseBody") ||
		m.anns.has("ResponseBody") || e.declared.anns.has("ResponseBody") || returnsEntity(m)
	o := outcomes{a: a, operation: id, controller: e.controller}
	o.invalidBody(request, mod)
	o.exceptions(w)
	if !rest {
		a.unsupported(symbol, "The handler renders a view; its response is not read.", id,
			a.ref(m.owner.file, m.node.Field("name"), symbol))
		return
	}
	o.success(e, w, mod.version, mapping)
	a.response(e, id)
}

// response emits the schema of a successful response.
func (a *analysis) response(e endpoint, id string) {
	m := e.method
	t := a.typeOf(m.owner, m.ret, a.envOf(e.controller, m.owner), 0)
	if t.kind == typeVoid {
		return
	}
	symbol := m.symbol()
	ref := a.ref(m.owner.file, m.ret, symbol)
	if t.kind == "unknown" {
		a.addGap(gapKey{reason: knowledge.GapUnsupportedSyntax, symbol: symbol, path: ref.Path, operation: id},
			"The type of the response is not stated.", id, ref)
		return
	}
	value := knowledge.Value{Condition: knowledge.ConditionSuccess, Type: a.neutral(t), Schema: a.schemaOf(t)}
	value.Enum, _ = a.enumOf(t)
	a.fact(knowledge.KindResponseSchema, id, "", value, sourceEvidence(ref))
	a.schema(t, id, 0)
}
