package spring

import (
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// outcomes is the outcome facts of one operation.
type outcomes struct {
	a          *analysis
	operation  string
	controller *class
}

func (o outcomes) emit(condition knowledge.Condition, status int, evidence []knowledge.Evidence) {
	value := knowledge.Value{Condition: condition, Status: status}
	// Equal declarations are merged later; a second derivation is not.
	id := knowledge.FactID(knowledge.KindOutcome, o.operation, "", value)
	if len(evidence) > 1 {
		if o.a.seen[id] {
			return
		}
		o.a.seen[id] = true
	}
	o.a.fact(knowledge.KindOutcome, o.operation, "", value, evidence...)
}

// success emits the statuses of a request that goes well.
func (o outcomes) success(e endpoint, w *walk, version string, mapping knowledge.SourceRef) {
	a, m := o.a, e.method
	symbol := m.symbol()
	computed := func() {
		a.unsupported(symbol, "The status is computed at run time.", o.operation, a.ref(m.owner.file, m.node.Field("name"), symbol))
	}
	sites := w.servlet
	if returnsEntity(m) {
		sites = append(w.entities, sites...)
	}
	succeeded, unknown := false, false
	for _, s := range sites {
		if s.unknown {
			unknown = true
			a.unsupported(symbol, "The status is computed at run time.", o.operation, s.ref)
			continue
		}
		condition, ok := namedCondition(s.status)
		if !ok {
			a.unsupported(symbol, "A status without a named condition is not recorded.", o.operation, s.ref)
			continue
		}
		succeeded = succeeded || condition == knowledge.ConditionSuccess
		o.emit(condition, s.status, []knowledge.Evidence{sourceEvidence(s.ref)})
	}
	if returnsEntity(m) {
		if !succeeded && !unknown {
			computed()
		}
		return
	}
	if succeeded || unknown {
		return
	}
	annotated := []struct {
		owner  *class
		anns   annotations
		symbol string
	}{
		{m.owner, m.anns, symbol}, {e.declared.owner, e.declared.anns, e.declared.symbol()},
		{e.controller, e.controller.anns, e.controller.short},
	}
	for _, at := range annotated {
		if status, ref, declared, ok := a.responseStatus(at.owner, at.anns, at.symbol); declared {
			if condition, named := namedCondition(status); ok && named {
				o.emit(condition, status, []knowledge.Evidence{sourceEvidence(ref)})
			} else {
				computed()
			}
			return
		}
	}
	if c := a.bodyAdvice; c != nil {
		a.unsupported(c.short, "A response body advice may change the status.", o.operation,
			a.ref(c.file, c.node.Field("name"), c.short))
		return
	}
	o.emit(knowledge.ConditionSuccess, 200, []knowledge.Evidence{a.ruleEvidence(ruleDefaultStatus, version, mapping)})
}

// invalidBody emits the status of a body that fails validation. The default
// holds only when no handler of the project takes the failure.
func (o outcomes) invalidBody(b body, mod *module) {
	if b.valid == (knowledge.SourceRef{}) || b.collected {
		return
	}
	exception := "MethodArgumentNotValidException"
	if mod.webflux {
		exception = "WebExchangeBindException"
	}
	h, ambiguous := o.a.handlerFor(o.controller, o.a.ancestors(exception, nil))
	if h == nil || !ambiguous && o.a.transparent(h) {
		o.emit(knowledge.ConditionInvalidInput, 400,
			[]knowledge.Evidence{o.a.ruleEvidence(ruleValidBody, mod.version, b.valid)})
		return
	}
	o.handled(h, ambiguous, knowledge.ConditionInvalidInput, b.valid, 400)
}

// handled emits what a handler answers for something that happens at a place.
// fallback is the status a handler hands on unchanged; 0 when there is none.
func (o outcomes) handled(h *handler, ambiguous bool, condition knowledge.Condition, at knowledge.SourceRef, fallback int) {
	a := o.a
	source := a.source(h)
	symbol := source.Symbol
	if ambiguous {
		a.unsupported(symbol, "Several handlers without an order match the same exception.", o.operation, source)
		return
	}
	sites, ok := a.handlerStatuses(h)
	for i := range sites {
		if sites[i].passed {
			sites[i].status, ok = fallback, ok && fallback != 0
		}
	}
	if !ok {
		a.unsupported(symbol, "The status of this handler is computed at run time.", o.operation, source)
		return
	}
	for _, s := range sites {
		o.emit(condition, s.status, chain(at, source, s.ref))
	}
}

// exceptions emits the outcome of every exception the operation can reach.
func (o outcomes) exceptions(w *walk) {
	for _, t := range w.thrown {
		o.exception(t)
	}
}

func (o outcomes) exception(t thrown) {
	a := o.a
	ancestors := a.ancestors(t.name, t.class)
	status, known, isStatusError := a.statusError(t)
	condition := knowledge.ExceptionCondition(t.name)
	if named, ok := namedCondition(status); t.class == nil && isStatusError && known && ok && status >= 400 {
		condition = named
	}
	if h, ambiguous := a.handlerFor(o.controller, ancestors); h != nil && (ambiguous || !a.transparent(h)) {
		fallback := 0
		if known {
			fallback = status
		}
		o.handled(h, ambiguous, condition, t.ref, fallback)
		return
	}
	if isStatusError {
		if !known {
			a.unsupported(t.in.symbol(), "The status is computed at run time.", o.operation, t.ref)
			return
		}
		links := []knowledge.SourceRef{t.ref}
		if t.class != nil {
			links = append(links, a.ref(t.class.file, t.class.node.Field("name"), t.class.short))
		}
		o.emit(condition, status, chain(links...))
		return
	}
	for c, depth := t.class, 0; c != nil && depth < maxTypeDepth; depth++ {
		if status, ref, declared, ok := a.responseStatus(c, c.anns, c.short); declared {
			if ok {
				o.emit(condition, status, chain(t.ref, ref))
				return
			}
			break
		}
		if len(c.extends) == 0 {
			break
		}
		c = a.resolve(c.file, c.extends[0].Text())
	}
	a.unsupported(t.name, "No handler or annotation states the status of this exception.", o.operation, t.ref)
}

// statusError reads the status of a ResponseStatusException or of a subclass.
func (a *analysis) statusError(t thrown) (status int, known, is bool) {
	const name = "ResponseStatusException"
	if t.class == nil {
		if t.name != name {
			return 0, false, false
		}
		args := t.node.Field("arguments").NamedChildren()
		if len(args) == 0 {
			return 0, false, true
		}
		status, known = a.status(t.in.owner, args[0])
		return status, known, true
	}
	c := t.class
	for depth := 0; depth < maxTypeDepth && len(c.extends) > 0; depth++ {
		if simpleName(c.extends[0].Text()) == name {
			return a.superStatus(c)
		}
		if c = a.resolve(c.file, c.extends[0].Text()); c == nil {
			break
		}
	}
	return 0, false, false
}

// superStatus reads the status a constructor passes to its superclass.
func (a *analysis) superStatus(c *class) (status int, known, is bool) {
	var find func(n syntax.Node)
	find = func(n syntax.Node) {
		if n.Kind() == "explicit_constructor_invocation" {
			if args := n.Field("arguments").NamedChildren(); len(args) > 0 && !known {
				status, known = a.status(c, args[0])
			}
		}
		for _, child := range n.NamedChildren() {
			find(child)
		}
	}
	for _, m := range c.methods {
		if m.ret.IsZero() {
			find(m.node)
		}
	}
	return status, known, true
}
