package spring

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// handler is one @ExceptionHandler method.
type handler struct {
	class  *class
	method *method // nil when the library handler is not overridden
	// internal is the override that every library status goes through.
	internal *method
	ann      annotation // zero for an override
	types    []string
	advice   bool
	order    int
}

var adviceNames = []string{"ControllerAdvice", "RestControllerAdvice"}

// loadHandlers reads the exception handlers of advices and controllers.
func (a *analysis) loadHandlers() {
	for _, c := range a.ordered {
		advice := a.stereotyped(c, adviceNames...)
		if slices.ContainsFunc(c.supers, func(n syntax.Node) bool { return strings.HasPrefix(n.Text(), "ResponseBodyAdvice") }) &&
			strings.Contains(c.node.Text(), "setStatusCode") {
			a.bodyAdvice = c
		}
		var internal *method
		if advice && !c.abstract && a.extendsEntityHandler(c) {
			a.libraryHandlers(c, a.orderOf(c))
			internal = a.override(c, "handleExceptionInternal", "createResponseEntity")
		}
		for _, m := range c.methods {
			an, ok := m.anns.find("ExceptionHandler")
			if !ok {
				continue
			}
			h := &handler{class: c, method: m, internal: internal, ann: an, advice: advice, order: a.orderOf(c)}
			if value, ok := an.arg("value", "exception"); ok {
				for _, n := range elements(value) {
					h.types = append(h.types, simpleName(strings.TrimSuffix(n.Text(), ".class")))
				}
			} else {
				for _, p := range m.params {
					name := simpleName(p.typ.Text())
					if a.isException(name, a.resolve(c.file, p.typ.Text())) || name == "Throwable" {
						h.types = append(h.types, name)
					}
				}
			}
			a.handlers = append(a.handlers, h)
		}
	}
}

// orderOf reads the @Order of an advice.
func (a *analysis) orderOf(c *class) int {
	order, ok := c.anns.find("Order")
	if !ok {
		return math.MaxInt32
	}
	n, ok := order.arg("value")
	if !ok {
		return math.MaxInt32
	}
	if s, _, ok := a.text(c, n, 0); ok {
		if v, err := strconv.Atoi(s); err == nil {
			return v
		}
	} else if strings.HasSuffix(n.Text(), "HIGHEST_PRECEDENCE") {
		return math.MinInt32
	}
	return math.MaxInt32
}

// applies reports whether an advice covers a controller.
func (a *analysis) applies(h *handler, controller *class) bool {
	restricted, matched := false, false
	for _, an := range h.class.anns {
		if !slices.Contains(adviceNames, an.name) {
			continue
		}
		for _, key := range []string{"value", "basePackages", "assignableTypes"} {
			value, ok := an.args[key]
			if !ok {
				continue
			}
			restricted = true
			for _, n := range elements(value) {
				if key == "assignableTypes" {
					target := a.resolve(h.class.file, strings.TrimSuffix(n.Text(), ".class"))
					matched = matched || slices.Contains(a.lineage(controller), target)
				} else if s, _, ok := a.text(h.class, n, 0); ok {
					matched = matched || strings.HasPrefix(controller.qualified, s+".")
				}
			}
		}
	}
	return (!restricted || matched) && (a.scope.app != nil || !a.otherService(h.class, controller))
}

// otherService reports an advice of another module that serves requests of its
// own. A module without controllers is taken for a shared library.
func (a *analysis) otherService(advice, controller *class) bool {
	from := a.module(advice.file)
	return from != a.module(controller.file) && slices.ContainsFunc(a.ordered, func(c *class) bool {
		return !c.abstract && a.module(c.file) == from && a.stereotyped(c, controllerNames...) &&
			!a.stereotyped(c, adviceNames...)
	})
}

// handlerFor picks the handler of an exception given by its ancestors. A
// handler of the controller wins over advices and then the order decides;
// within one class the closest type does. ambiguous is set when several
// classes of the same rank match, since nothing states which one is used.
func (a *analysis) handlerFor(controller *class, chain []string) (best *handler, ambiguous bool) {
	rank := func(h *handler) (int, bool) {
		depth := len(chain)
		for _, t := range h.types {
			if i := slices.Index(chain, t); i >= 0 && i < depth {
				depth = i
			}
		}
		if depth == len(chain) {
			return 0, false
		}
		if h.advice {
			return depth, a.applies(h, controller)
		}
		return depth, slices.Contains(a.lineage(controller), h.class)
	}
	bestDepth := 0
	for _, h := range a.handlers {
		depth, ok := rank(h)
		if !ok {
			continue
		}
		switch {
		case best == nil || !h.advice && best.advice || h.advice && best.advice && h.order < best.order:
			best, bestDepth, ambiguous = h, depth, false
		case h.advice != best.advice || h.order > best.order && h.advice:
		case h.class == best.class || !h.advice:
			if depth < bestDepth {
				best, bestDepth = h, depth
			}
		default:
			ambiguous = true
		}
	}
	return best, ambiguous
}

// statuses walks a handler and returns the statuses it answers with.
func (a *analysis) statuses(h *handler, m *method) (sites []statusSite, viaInternal, resolved bool) {
	w := a.newWalk("")
	w.method(h.class, m, 0, nil)
	w.finish()
	if len(w.thrown) > 0 {
		sites, resolved = a.rethrown(w.thrown)
		return sites, false, resolved
	}
	switch {
	case returnsEntity(m) || w.viaInternal:
		sites = w.entities
	case len(w.problems) > 0:
		sites = w.problems
	case strings.Contains(m.ret.Text(), "ProblemDetail") || strings.Contains(m.ret.Text(), "ErrorResponse"):
		return nil, false, false
	default:
		if status, ref, declared, ok := a.responseStatus(h.class, m.anns, m.symbol()); declared {
			return []statusSite{{status: status, ref: ref}}, false, ok
		}
		if len(w.servlet) > 0 {
			sites = w.servlet
			break
		}
		// Without a stated status the response is a 200.
		return []statusSite{{status: 200, ref: a.ref(h.class.file, m.node.Field("name"), m.symbol())}}, false, true
	}
	if slices.ContainsFunc(sites, func(s statusSite) bool { return s.unknown }) {
		return nil, false, false
	}
	return sites, w.viaInternal, len(sites) > 0
}

// replaced returns the statuses the override of the library handler puts in
// place of the one it is given; none when it hands it on.
func (a *analysis) replaced(h *handler) (sites []statusSite, resolved bool) {
	if h.internal == nil {
		return nil, true
	}
	found, _, ok := a.statuses(h, h.internal)
	for _, s := range found {
		if !s.passed {
			sites = append(sites, s)
		}
	}
	return sites, ok
}

// handlerStatuses returns what a handler answers with. A passed site stands for
// the status the exception had before.
func (a *analysis) handlerStatuses(h *handler) (sites []statusSite, resolved bool) {
	through := h.ann.node.IsZero()
	if h.method != nil {
		var via bool
		if sites, via, resolved = a.statuses(h, h.method); !resolved {
			return nil, false
		}
		through = through || via
	} else {
		sites = []statusSite{{passed: true}}
	}
	if !through {
		return sites, true
	}
	replaced, ok := a.replaced(h)
	if !ok {
		return nil, false
	}
	if len(replaced) > 0 {
		return replaced, true
	}
	return sites, true
}

// transparent reports a library handler that leaves the status as it is.
func (a *analysis) transparent(h *handler) bool {
	if h.method != nil {
		return false
	}
	replaced, ok := a.replaced(h)
	return ok && len(replaced) == 0
}

// source cites where a handler is declared.
func (a *analysis) source(h *handler) knowledge.SourceRef {
	m := h.method
	if m == nil {
		m = h.internal
	}
	switch {
	case !h.ann.node.IsZero():
		return a.ref(h.class.file, h.ann.node, m.symbol())
	case m != nil:
		return a.ref(m.owner.file, m.node.Field("name"), m.symbol())
	default:
		return a.ref(h.class.file, h.class.node.Field("name"), h.class.short)
	}
}

// rethrown reads the statuses of a handler that answers by throwing.
func (a *analysis) rethrown(found []thrown) ([]statusSite, bool) {
	var sites []statusSite
	for _, t := range found {
		status, known, is := a.statusError(t)
		if !is || !known {
			return nil, false
		}
		sites = append(sites, statusSite{status: status, ref: t.ref})
	}
	return sites, true
}

// responseStatus reads @ResponseStatus. declared reports whether it is there
// and ok whether its status could be read.
func (a *analysis) responseStatus(c *class, anns annotations, symbol string) (status int, ref knowledge.SourceRef, declared, ok bool) {
	an, declared := anns.find("ResponseStatus")
	if !declared {
		return 0, ref, false, false
	}
	ref = a.ref(c.file, an.node, symbol)
	value, has := an.arg("value", "code")
	if !has {
		return 500, ref, true, true // the default of the annotation
	}
	status, ok = a.status(c, value)
	return status, ref, true, ok
}
