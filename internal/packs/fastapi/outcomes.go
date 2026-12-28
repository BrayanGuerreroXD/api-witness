package fastapi

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

var statusConditions = map[int]knowledge.Condition{
	400: knowledge.ConditionInvalidInput, 401: knowledge.ConditionUnauthenticated,
	403: knowledge.ConditionForbidden, 404: knowledge.ConditionNotFound,
	409: knowledge.ConditionConflict, 422: knowledge.ConditionInvalidInput,
}

// conditionFor names the condition of a status; exception is used when the
// status has no name of its own.
func conditionFor(status int, exception string) knowledge.Condition {
	if status < 400 {
		return knowledge.ConditionSuccess
	}
	if c, ok := statusConditions[status]; ok {
		return c
	}
	return knowledge.ExceptionCondition(exception)
}

func (a *analysis) outcome(operation string, condition knowledge.Condition, status int, evidence ...knowledge.Evidence) {
	a.fact(knowledge.KindOutcome, operation, "", knowledge.Value{Condition: condition, Status: status}, evidence...)
}

// invalidInput emits the outcome of a rejected request: the documented 422,
// unless the project replaces the handler.
func (a *analysis) invalidInput(r *route, operation string, trigger input, t handlerTable) {
	at := a.ix.Ref(trigger.file, trigger.node, trigger.symbol)
	h, overridden := t.by[validationError]
	switch {
	case overridden && h.unreadable:
		a.gap(knowledge.GapUnsupportedSyntax, validationError, h.file, h.node,
			"The handler of rejected input answers with a status that cannot be read.")
	case overridden && !h.passthrough:
		a.outcome(operation, knowledge.ConditionInvalidInput, h.status, sources(append([]knowledge.SourceRef{at}, h.refs...)...)...)
	case !overridden && t.unknown != nil:
		a.gap(knowledge.GapUnsupportedSyntax, "exception_handler", t.unknown.file, t.unknown.node,
			"An exception handler may replace the status of rejected input.")
	default:
		a.byRule(operation, invalidInputRule, r.file, at)
	}
}

// raisedOutcome emits what an exception that reaches the client answers.
func (a *analysis) raisedOutcome(operation string, x exception, t handlerTable) {
	status, handled := x.status, false
	h, found := a.lookup(t, x)
	unreadable := func() {
		reason, message := knowledge.GapUnsupportedSyntax, "The status of this error is computed while running."
		if x.outside { // no code of the repository can show it
			reason = knowledge.GapExternalType
			message = "The status of this error is the one a library gives it, and that code is not in the repository."
		}
		a.gap(reason, x.symbol, x.file, x.node, message)
	}
	switch {
	case found && h.unreadable, found && h.passthrough && !x.http:
		unreadable()
		return
	case found && !h.passthrough:
		status, handled = h.status, true
	case !found && !x.http:
		if t.unknown != nil {
			a.gap(knowledge.GapUnsupportedSyntax, "exception_handler", t.unknown.file, t.unknown.node,
				"An exception handler cannot be read, so the status of some errors is not known.")
		}
		return // an unhandled exception declares no status
	}
	if status == 0 {
		unreadable()
		return
	}
	condition := conditionFor(status, x.name)
	switch {
	case !x.http:
		condition = knowledge.ExceptionCondition(x.name)
	case status < 400:
		condition = knowledge.ConditionSuccess
	}
	refs := append([]knowledge.SourceRef{x.at}, x.calls...)
	if handled {
		refs = append(refs, h.refs...)
	}
	evidence := sources(refs...)
	if len(evidence) > 0 {
		evidence[0].Parts = defaults(x.defaults)
	}
	a.code.used = append(a.code.used, x.defaults...)
	a.outcome(operation, condition, status, evidence...)
}

// success emits the outcomes of a request that is served.
func (a *analysis) success(r *route, operation string) {
	symbol := r.handler.symbol()
	ans := a.code.answersOf(r.handler)
	for _, node := range ans.runtime {
		a.gap(knowledge.GapUnsupportedSyntax, symbol, r.handler.file, node,
			"The status of this response is computed while running.")
	}
	for _, x := range ans.set {
		a.outcome(operation, conditionFor(x.status, symbol), x.status, sources(a.ix.Ref(r.handler.file, x.node, symbol))...)
	}
	if ans.always {
		return
	}
	declared, ok := r.call.arg("status_code")
	if !ok || declared.kind == exprNone {
		// A status assigned while running replaces the default.
		if !slices.ContainsFunc(ans.runtime, func(n nodeT) bool { return n.Kind() == "assignment" }) {
			a.byRule(operation, successRule, r.file, a.ix.Ref(r.file, r.node, symbol))
		}
		return
	}
	at := declared.node
	for _, k := range r.call.kw {
		if k.name == "status_code" {
			at = k.node
		}
	}
	mark := len(a.code.used)
	status, readable := a.code.status(r.scope, declared, 0)
	if !readable {
		a.gap(knowledge.GapUnsupportedSyntax, symbol, r.file, at, "The declared status cannot be read.")
		return
	}
	evidence := sources(a.ix.Ref(r.file, at, symbol))
	if len(evidence) > 0 {
		evidence[0].Parts = defaults(a.code.used[mark:])
	}
	a.outcome(operation, conditionFor(status, symbol), status, evidence...)
}

// responseSchema emits the shape of a served response: response_model, else the
// return annotation.
func (a *analysis) responseSchema(r *route, operation string) {
	c := a.code
	var (
		e    expr
		s    = r.scope
		file = r.file
		at   nodeT
	)
	if model, ok := r.call.arg("response_model"); ok {
		e = model
		for _, k := range r.call.kw {
			if k.name == "response_model" {
				at = k.node
			}
		}
	} else {
		at = r.handler.node.Field("return_type")
		if at.IsZero() {
			return
		}
		e, s, file = convert(at), r.handler.scope.child(r.handler.node, r.handler.owner), r.handler.file
	}
	if e.kind == exprNone {
		return
	}
	if e.kind == exprName {
		if _, is := c.responseClass(s, e.text); is {
			return
		}
	}
	if v, ok := r.call.arg("response_model_by_alias"); ok && v.text == "False" {
		c.byName = true
		defer func() { c.byName = false }()
	}
	t := c.typeOf(s, e, nil, 0)
	if t.kind == kindSpecial || t.kind == kindPlain || t.typ == "unknown" && t.external == "" {
		return
	}
	value := knowledge.Value{Condition: knowledge.ConditionSuccess}
	valueType(t.typ, &value)
	if t.external != "" {
		value.Schema, value.Type = externalType(t)
		a.gap(knowledge.GapExternalType, t.external, file, at,
			"This response model comes from a library; its fields are not known.")
	}
	a.fact(knowledge.KindResponseSchema, operation, "", value, sources(a.ix.Ref(file, at, r.handler.symbol()))...)
}
