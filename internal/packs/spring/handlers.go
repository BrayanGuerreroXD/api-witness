package spring

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// handler is one @ExceptionHandler method.
type handler struct {
	class  *class
	method *method
	ann    annotation
	types  []string
	advice bool
	order  int
}

var adviceNames = []string{"ControllerAdvice", "RestControllerAdvice"}

// loadHandlers reads the exception handlers of advices and controllers.
func (a *analysis) loadHandlers() {
	for _, c := range a.ordered {
		advice := a.stereotyped(c, adviceNames...)
		for _, s := range c.supers {
			if advice && simpleName(s.Text()) == "ResponseEntityExceptionHandler" {
				for _, m := range c.methods {
					if strings.HasPrefix(m.name, "handle") && m.anns.has("Override") {
						a.unsupported(m.symbol(), "An override of a library exception handler is not read.", "",
							a.ref(c.file, m.node, m.symbol()))
					}
				}
			}
		}
		for _, m := range c.methods {
			an, ok := m.anns.find("ExceptionHandler")
			if !ok {
				continue
			}
			h := &handler{class: c, method: m, ann: an, advice: advice, order: math.MaxInt32}
			if order, ok := c.anns.find("Order"); ok {
				if n, ok := order.arg("value"); ok {
					if s, _, ok := a.text(c, n, 0); ok {
						if v, err := strconv.Atoi(s); err == nil {
							h.order = v
						}
					} else if strings.HasSuffix(n.Text(), "HIGHEST_PRECEDENCE") {
						h.order = math.MinInt32
					}
				}
			}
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
	return !restricted || matched
}

// handlerFor picks the handler of an exception given by its ancestors. A
// handler of the controller wins over advices; among advices the order and then
// the closest type decide. ambiguous is set when neither settles it.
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
		case best == nil || !h.advice && best.advice || h.advice == best.advice && h.order < best.order ||
			h.advice == best.advice && h.order == best.order && depth < bestDepth:
			best, bestDepth, ambiguous = h, depth, false
		case h.advice == best.advice && h.order == best.order && depth == bestDepth && h.class != best.class:
			ambiguous = true
		}
	}
	return best, ambiguous
}

// handlerStatuses returns the statuses a handler answers with.
func (a *analysis) handlerStatuses(h *handler) (sites []statusSite, resolved bool) {
	w := a.newWalk("")
	w.method(h.class, h.method, 0, nil)
	m := h.method
	if len(w.thrown) > 0 {
		return a.rethrown(w.thrown)
	}
	switch {
	case returnsEntity(m):
		sites = w.entities
	case len(w.problems) > 0:
		sites = w.problems
	case strings.Contains(m.ret.Text(), "ProblemDetail") || strings.Contains(m.ret.Text(), "ErrorResponse"):
		return nil, false
	default:
		if status, ref, declared, ok := a.responseStatus(h.class, m.anns, m.symbol()); declared {
			return []statusSite{{status: status, ref: ref}}, ok
		}
		if len(w.servlet) > 0 {
			sites = w.servlet
			break
		}
		// Without a stated status the response is a 200.
		return []statusSite{{status: 200, ref: a.ref(h.class.file, m.node.Field("name"), m.symbol())}}, true
	}
	for _, s := range sites {
		if s.unknown {
			return nil, false
		}
	}
	return sites, len(sites) > 0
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
