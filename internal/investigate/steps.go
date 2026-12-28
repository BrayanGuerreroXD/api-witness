package investigate

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/reader"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
)

// link is a step whose symbols and quote have been located.
type link struct {
	step     Step
	from, to target
	file     *reader.File
	quote    span
	within   reader.Symbol // the declaration that holds the quote
}

// inside returns the declaration of a target that holds the whole quote.
func inside(t target, f *reader.File, q span) (reader.Symbol, bool) {
	for _, s := range t.decls {
		if all, _ := declaration(s); s.File == f.Path && all.holds(q) {
			return s, true
		}
	}
	return reader.Symbol{}, false
}

// header returns the declaration of a target whose header holds the quote.
func header(t target, f *reader.File, q span) (reader.Symbol, bool) {
	for _, s := range t.decls {
		all, end := declaration(s)
		// A quoted header often ends with the brace that opens the body.
		if strings.HasPrefix(s.Node.Field("body").Text(), "{") {
			end++
		}
		if s.File == f.Path && (span{all.start, end}).holds(q) {
			return s, true
		}
	}
	return reader.Symbol{}, false
}

// mentions returns the identifiers of the quote that refer to a type.
func (p *codebase) mentions(f *reader.File, q span, t target) []syntax.Node {
	return nodes(f, q, func(n syntax.Node) bool {
		if !isName(n) {
			return false
		}
		if t.external != "" {
			return n.Text() == t.external && imports(f, n.Text(), externalThrowables[t.external]...)
		}
		s, ok := p.index.Resolve(f.Path, n.Text())
		return ok && s.Qualified == t.qualified && s.File == t.first().File
	})
}

// verify proves one step from its citation (IN-5) and sets the declaration that
// holds it. chain is the steps verified before it, and exception the one the
// trace throws, if any.
func (p *codebase) verify(l *link, chain []*link) error {
	switch l.step.Relation {
	case RelCalls:
		return p.verifyCall(l)
	case RelThrows:
		return p.verifyThrow(l)
	case RelHandledBy:
		return p.verifyHandler(l, chain)
	case RelImplements:
		return p.verifyImplements(l)
	case RelInjects, RelValidates:
		return p.verifyUse(l)
	case RelReturns:
		return p.verifyReturn(l)
	}
	return fmt.Errorf("unknown relation %q", short(l.step.Relation))
}

var errOutsideFrom = errors.New("the quote is not inside the declaration of \"from\"; cite the code of that symbol")

func (p *codebase) verifyCall(l *link) error {
	from, ok := inside(l.from, l.file, l.quote)
	if !ok || !l.from.runs() {
		return errOutsideFrom
	}
	if len(l.to.decls) == 0 || !isType(l.to.first()) && !l.to.runs() {
		return errors.New("a call must end at a method, a function or a class of the project")
	}
	l.within = from
	decl, body := declaration(from)
	// Decorators and default values run elsewhere: only the body calls.
	for _, n := range nodes(l.file, span{body, decl.end}, func(syntax.Node) bool { return true }) {
		if c, ok := asCall(n); ok && c.quoted(l.quote) && ownCode(n, from) &&
			p.reaches(l.file, from, c, l.to.first()) {
			return nil
		}
	}
	return fmt.Errorf("the quoted code does not show %q calling %q; cite the call, and use an \"implements\" "+
		"step to go from an interface to its implementation", short(l.step.From), short(l.step.To))
}

func (p *codebase) verifyThrow(l *link) error {
	from, ok := inside(l.from, l.file, l.quote)
	if !ok || !l.from.runs() {
		return errOutsideFrom
	}
	l.within = from
	decl, _ := declaration(from)
	for _, n := range nodes(l.file, decl, func(n syntax.Node) bool {
		return n.Kind() == "throw_statement" || n.Kind() == "raise_statement"
	}) {
		values := n.NamedChildren()
		if len(values) == 0 || !l.quote.holds(span{spanOf(n).start, spanOf(values[0]).start}) || !ownCode(n, from) {
			continue
		}
		// Only a construction or the class itself names what is thrown.
		name := values[0]
		switch name.Kind() {
		case "object_creation_expression":
			name = name.Field("type")
		case "new_expression":
			name = name.Field("constructor")
		case "call":
			name = name.Field("function")
		case "identifier":
		default:
			continue
		}
		if slices.ContainsFunc(p.mentions(l.file, l.quote, l.to), func(m syntax.Node) bool {
			return spanOf(name) == spanOf(m)
		}) {
			return nil
		}
	}
	return fmt.Errorf("the quoted code has no statement of %q that throws %q; quote the throw statement",
		short(l.step.From), short(l.step.To))
}

func (p *codebase) verifyImplements(l *link) error {
	if len(l.from.decls) == 0 || len(l.to.decls) == 0 {
		return errors.New("\"implements\" joins two symbols of the project")
	}
	base, impl := l.from.first(), l.to.first()
	method := !isType(base)
	if method {
		b, okB := p.owner(base)
		i, okI := p.owner(impl)
		if !okB || !okI || isType(impl) || base.Name != impl.Name {
			return errors.New("\"implements\" joins a method to the method of the same name that implements it")
		}
		base, impl = b, i
	}
	if !isType(impl) || impl.Abstract || impl.Kind == reader.KindInterface || base.Qualified == impl.Qualified ||
		!slices.ContainsFunc(p.lineage(impl), func(a ancestor) bool { return a.name == base.Qualified }) {
		return fmt.Errorf("%q does not implement %q", short(l.step.To), short(l.step.From))
	}
	s, ok := header(l.to, l.file, l.quote)
	if !ok && method {
		owner := target{qualified: impl.Qualified, decls: []reader.Symbol{impl}}
		s, ok = header(owner, l.file, l.quote)
	}
	if !ok {
		return errors.New("the quote must be the declaration of \"to\" or the header of its class")
	}
	l.within = s
	return nil
}

// verifyUse proves "injects" and "validates": the quote declares a field or a
// parameter of the type "to". Validation also needs a validation marker on it.
func (p *codebase) verifyUse(l *link) error {
	holder := l.from
	from, ok := inside(holder, l.file, l.quote)
	if !ok && l.step.Relation == RelInjects && len(holder.decls) > 0 {
		if o, has := p.owner(holder.first()); has {
			from, ok = inside(target{qualified: o.Qualified, decls: []reader.Symbol{o}}, l.file, l.quote)
		}
	}
	if !ok {
		return errOutsideFrom
	}
	l.within = from
	if len(l.to.decls) == 0 || !isType(l.to.first()) {
		return errors.New("\"to\" must be a type of the project")
	}
	for _, m := range p.mentions(l.file, l.quote, l.to) {
		for n := m.Parent(); !n.IsZero(); n = n.Parent() {
			switch n.Kind() {
			case "formal_parameter", "required_parameter", "typed_parameter", "typed_default_parameter",
				"field_declaration", "public_field_definition":
				if l.step.Relation == RelInjects {
					return nil
				}
				if slices.ContainsFunc(markers(l.file, spanOf(n)), func(k marker) bool { return validationMarkers[k.name] }) {
					return nil
				}
			}
		}
	}
	return fmt.Errorf("the quoted code does not declare a field or parameter of type %q that shows %q",
		short(l.step.To), l.step.Relation)
}

func (p *codebase) verifyReturn(l *link) error {
	from, ok := inside(l.from, l.file, l.quote)
	if !ok || !l.from.runs() {
		return errOutsideFrom
	}
	l.within = from
	decl, headerEnd := declaration(from)
	self := l.to.same(l.from)
	returns := nodes(l.file, decl, func(n syntax.Node) bool {
		return n.Kind() == "return_statement" && l.quote.holds(span{spanOf(n).start, spanOf(n).start + len("return")}) &&
			ownCode(n, from)
	})
	if self {
		status := slices.ContainsFunc(markers(l.file, span{decl.start, headerEnd}), func(k marker) bool {
			return statusMarkers[k.name] && l.quote.holds(k.at)
		})
		if len(returns) > 0 || status {
			return nil
		}
	} else if len(returns) > 0 && len(l.to.decls) > 0 {
		declared := spanOf(from.Node.Field("type"))
		if t := from.Node.Field("return_type"); !t.IsZero() {
			declared = spanOf(t)
		}
		for _, m := range p.mentions(l.file, l.quote, l.to) {
			at := spanOf(m)
			if declared.holds(at) || slices.ContainsFunc(returns, func(r syntax.Node) bool { return spanOf(r).holds(at) }) {
				return nil
			}
		}
	}
	return fmt.Errorf("the quoted code does not show %q returning %q; quote the return statement that names it",
		short(l.step.From), short(l.step.To))
}
