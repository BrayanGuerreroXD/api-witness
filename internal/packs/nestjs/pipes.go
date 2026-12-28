package nestjs

import (
	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// pipeUse is a pipe that can reject the request.
type pipeUse struct {
	pipe    component
	rule    string
	trigger knowledge.SourceRef // the parameter it applies to
}

// validated finds the ValidationPipe that checks a value of a DTO class. Nest
// runs global pipes first, then those of the controller, route and parameter.
func (a *analysis) validated(r route, t *rtype, params []component, operation string, ref knowledge.SourceRef, in *input) bool {
	if t.class == nil || t.class.iface {
		return false
	}
	chain := append(append([]component{}, a.app.pipes...), a.graph.pipes...)
	chain = append(chain, a.applied(r, "UsePipes")...)
	for _, c := range append(chain, params...) {
		switch {
		case c.module == "@nestjs/common" && c.name == "ValidationPipe":
			if !a.hasValidators(t.class, operation) {
				return false
			}
			in.pipes = append(in.pipes, pipeUse{c, ruleValidation, ref})
			return true
		case c.module == "@nestjs/common":
		default:
			a.unsupported(c.name, "What this pipe does with the body is not read.", operation, c.ref)
			return false
		}
	}
	return false
}

// hasValidators reports a class that class-validator can reject.
func (a *analysis) hasValidators(c *class, operation string) bool {
	for _, p := range a.propsOf(c, nil, operation, 0) {
		for _, d := range p.decs {
			if d.module == validatorPackage || a.custom(p.owner.file, d) {
				return true
			}
		}
	}
	return false
}

// pipeOutcome emits the status of a request that a pipe rejects.
func (a *analysis) pipeOutcome(r route, operation string, use pipeUse) {
	c := use.pipe
	status := 400
	var option knowledge.SourceRef
	if !c.options.IsZero() {
		if c.options.Kind() != "object" {
			a.unsupported(c.name, "The options of this pipe cannot be read, so its status is not known.", operation, c.ref)
			return
		}
		factory, open := property(c.options, "exceptionFactory")
		if !factory.IsZero() || open {
			a.unsupported(c.name, "An exception factory decides the status of a rejected request.", operation, c.ref)
			return
		}
		if n, _ := property(c.options, "errorHttpStatusCode"); !n.IsZero() {
			v, ok := a.status(c.file, n, nil)
			if !ok {
				a.unsupported(c.name, "The status of a rejected request is computed at run time.", operation, c.ref)
				return
			}
			status, option = v, a.ref(c.file, n, c.name)
		}
	}
	name := exceptionOf(status)
	evidence := []knowledge.Evidence{a.ruleEvidence(use.rule, c.ref)}
	if option != (knowledge.SourceRef{}) {
		evidence = chain(option, use.trigger)
	}
	a.raise(r, operation, raised{
		name: name, condition: knowledge.ConditionInvalidInput, status: status, known: true,
		keys: []string{name, "HttpException", "Error"}, at: c.ref, evidence: evidence,
	})
}
