package investigate

import (
	"errors"
	"fmt"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// verifyReturn proves "returns". To itself, the quote shows where the symbol
// answers: a return statement or a status marker. To a type, the quote names
// the type where the symbol states what it returns, in its declared return
// type or in a return statement, and the symbol does return a value.
func (p *codebase) verifyReturn(l *link) error {
	from, ok := inside(l.from, l.file, l.quote)
	if !ok {
		return outsideFrom(l)
	}
	if !l.from.runs() {
		return errNotRunnable
	}
	l.within = from
	decl, headerEnd := declaration(from)
	all := nodes(l.file, decl, func(n syntax.Node) bool {
		return n.Kind() == "return_statement" && ownCode(n, from)
	})
	quoted := slices.DeleteFunc(slices.Clone(all), func(n syntax.Node) bool {
		return !l.quote.holds(span{spanOf(n).start, spanOf(n).start + len("return")})
	})
	if l.to.same(l.from) {
		status := slices.ContainsFunc(markers(l.file, span{decl.start, headerEnd}), func(k marker) bool {
			return statusMarkers[k.name] && l.quote.holds(k.at)
		})
		if len(quoted) > 0 || status {
			return nil
		}
		return fmt.Errorf("to show where %q answers, quote one of its return statements, starting at the word "+
			"\"return\", or the status annotation on its declaration", short(l.step.From))
	}
	if len(l.to.decls) == 0 || !isType(l.to.first()) {
		return fmt.Errorf("\"to\" of a \"returns\" step is a type of the project, or %q itself", short(l.step.From))
	}
	if !slices.ContainsFunc(all, func(n syntax.Node) bool { return len(n.NamedChildren()) > 0 }) {
		return fmt.Errorf("%q has no statement that returns a value; end the step at the method that returns %q",
			short(l.step.From), short(l.step.To))
	}
	declared := declaredType(from)
	for _, m := range p.mentions(l.file, l.quote, l.to) {
		at := spanOf(m)
		if declared.holds(at) || slices.ContainsFunc(quoted, func(r syntax.Node) bool { return spanOf(r).holds(at) }) {
			return nil
		}
	}
	return p.howToShowReturn(l, from, all, declared)
}

// howToShowReturn says which quote would prove that a symbol returns a type,
// or that none would.
func (p *codebase) howToShowReturn(l *link, from reader.Symbol, returns []syntax.Node, declared span) error {
	named := p.mentions(l.file, declared, l.to)
	if len(named) > 0 {
		return fmt.Errorf("the declared return type of %q names %q: quote its declaration line, the one that holds "+
			"that return type, such as \"%s %s(\"", short(l.step.From), short(l.step.To), short(l.step.To), short(from.Name))
	}
	for _, r := range returns {
		if len(p.mentions(l.file, spanOf(r), l.to)) > 0 {
			return fmt.Errorf("quote the return statement of %q that names %q, the one at line %d, starting at the "+
				"word \"return\"", short(l.step.From), short(l.step.To), r.Range().StartLine)
		}
	}
	return fmt.Errorf("neither the declared return type of %q nor a return statement of it names %q, so this "+
		"cannot be shown: do not claim it, and use the declared type if it is one of the project",
		short(l.step.From), short(l.step.To))
}

// declaredType is the range of the return type written on a method; empty when
// it has none.
func declaredType(s reader.Symbol) span {
	if t := s.Node.Field("return_type"); !t.IsZero() {
		return spanOf(t)
	}
	if t := s.Node.Field("type"); !t.IsZero() {
		return spanOf(t)
	}
	return span{}
}

var (
	errNotRunnable = errors.New("\"from\" of this step must be a method or a function; write it as Class.method")
)

// outsideFrom says where the quote of a step has to come from.
func outsideFrom(l *link) error {
	return fmt.Errorf("the quote is not inside the declaration of %q, the \"from\" of this step; quote lines "+
		"of its own code", short(l.step.From))
}
