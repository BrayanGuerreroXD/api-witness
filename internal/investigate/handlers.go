package investigate

import (
	"errors"
	"fmt"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// handler is a method of the project that handles some exception.
type handler struct {
	symbol   reader.Symbol
	distance int  // to the nearest exception type it names
	local    bool // handles only its own class
	unsure   bool // names a broad library type that may or may not take it
}

// broad is the distance of a handler that names a broad library type.
const broad = 1000

// handlers returns the handlers that would take the exception: those of the
// classes of the chain before the global ones, and the nearest type first.
func (p *codebase) handlers(lineage []ancestor, chain []*link) ([]handler, error) {
	owners := map[string]bool{}
	for _, l := range chain {
		for _, s := range l.from.decls {
			owners[s.Owner] = true
		}
	}
	var found []handler
	for _, s := range p.symbols {
		if s.Kind != reader.KindMethod && s.Kind != reader.KindFunction {
			continue
		}
		f, _ := p.index.File(s.File)
		decl, end := declaration(s)
		own := markers(f, span{decl.start, end})
		h := handler{symbol: s, distance: -1}
		var outer []marker
		if o, ok := p.owner(s); ok {
			all, bodyAt := declaration(o)
			outer = markers(f, span{all.start, bodyAt})
		}
		if s.Name == "catch" {
			own = append(own, outer...)
		}
		for _, m := range own {
			if !handlerMarkers[m.name] {
				continue
			}
			types := nodes(f, spanOf(m.args), isName)
			if m.args.IsZero() || len(types) == 0 {
				params := spanOf(s.Node.Field("parameters"))
				types = nodes(f, params, isName)
			}
			for _, n := range types {
				for _, a := range lineage {
					named := n.Text() == lastName(a.name)
					if t, ok := p.index.Resolve(f.Path, n.Text()); ok {
						named = t.Qualified == a.name
					}
					if named && (h.distance < 0 || a.distance < h.distance) {
						h.distance = a.distance
					}
				}
				if catchAll[n.Text()] && h.distance < 0 {
					h.distance, h.unsure = broad, !universal[n.Text()]
				}
			}
			if h.distance < 0 || !scopedMarkers[m.name] {
				continue
			}
			i := slices.IndexFunc(outer, func(k marker) bool { return globalMarkers[k.name] })
			switch {
			case i < 0:
				h.local = true
				if !owners[s.Owner] {
					h.distance = -1 // of an unrelated class
				}
			case !outer[i].args.IsZero():
				return nil, errors.New("a global handler is limited by arguments, so whether it applies cannot be checked")
			}
		}
		if h.distance >= 0 {
			found = append(found, h)
		}
	}
	if slices.ContainsFunc(found, func(h handler) bool { return h.local }) {
		found = slices.DeleteFunc(found, func(h handler) bool { return !h.local })
	}
	if len(found) > 0 {
		best := slices.MinFunc(found, func(a, b handler) int { return a.distance - b.distance }).distance
		found = slices.DeleteFunc(found, func(h handler) bool { return h.distance != best })
	}
	return found, nil
}

func (p *codebase) hasStatusMarker(s reader.Symbol) bool {
	f, ok := p.index.File(s.File)
	if !ok {
		return false
	}
	all, end := declaration(s)
	return slices.ContainsFunc(markers(f, span{all.start, end}), func(m marker) bool { return statusMarkers[m.name] })
}

// verifyHandler proves "handled_by": either the handler that takes the thrown
// exception, or the exception class that states its own status.
func (p *codebase) verifyHandler(l *link, chain []*link) error {
	if len(chain) == 0 || chain[len(chain)-1].step.Relation != RelThrows {
		return errors.New("\"handled_by\" comes right after the \"throws\" step of that exception: add that step first")
	}
	if len(l.from.decls) == 0 || !isType(l.from.first()) || len(l.to.decls) == 0 {
		return errors.New("\"handled_by\" goes from the exception type of the project to the method that handles " +
			"it, or to the exception class itself when its annotation states the status")
	}
	lineage := p.lineage(l.from.first())
	candidates, err := p.handlers(lineage, chain)
	if err != nil {
		return err
	}
	if isType(l.to.first()) {
		if len(candidates) > 0 {
			return fmt.Errorf("a handler method takes %q: set \"to\" to that method, not to a class", short(l.step.From))
		}
		for _, a := range lineage {
			marked := a.symbol.Name != "" && p.hasStatusMarker(a.symbol)
			if a.name != l.to.qualified {
				if marked {
					return fmt.Errorf("%q states a status before %q does", short(a.name), short(l.step.To))
				}
				continue
			}
			s, ok := header(l.to, l.file, l.quote)
			quoted := ok && slices.ContainsFunc(markers(l.file, l.quote), func(m marker) bool { return statusMarkers[m.name] })
			if !marked || !quoted {
				return errors.New("quote the status annotation together with the declaration line of the exception class")
			}
			l.within = s
			return nil
		}
		return fmt.Errorf("%q is not %q nor one of its supertypes; name the handler method instead", short(l.step.To),
			short(l.step.From))
	}
	s, ok := inside(l.to, l.file, l.quote)
	if !ok {
		return fmt.Errorf("quote lines of %q, the handler, including what states the status", short(l.step.To))
	}
	l.within = s
	i := slices.IndexFunc(candidates, func(h handler) bool {
		return h.symbol.Qualified == l.to.qualified && h.symbol.File == l.file.Path
	})
	if i < 0 {
		return fmt.Errorf("%q does not handle %q, or a nearer handler does; search_symbols shows the other "+
			"handlers, name the nearest one", short(l.step.To), short(l.step.From))
	}
	if candidates[i].unsure {
		return fmt.Errorf("whether %q takes %q cannot be checked, so this cannot be shown: do not claim it",
			short(l.step.To), short(l.step.From))
	}
	if len(candidates) > 1 {
		return fmt.Errorf("several handlers take %q equally; which one runs cannot be checked: do not claim it",
			short(l.step.From))
	}
	return nil
}

// caught reports whether a statement at the quote is inside a try block that
// may catch one of the exception types, which would keep it from the caller.
func (p *codebase) caught(f *reader.File, q span, lineage []ancestor) bool {
	for _, n := range nodes(f, q, func(syntax.Node) bool { return true }) {
		for child, parent := n, n.Parent(); !parent.IsZero(); child, parent = parent, parent.Parent() {
			if parent.Kind() != "try_statement" && parent.Kind() != "try_with_resources_statement" {
				continue
			}
			if k := child.Kind(); k == "catch_clause" || k == "except_clause" || k == "finally_clause" {
				continue
			}
			for _, clause := range parent.NamedChildren() {
				if clause.Kind() != "catch_clause" && clause.Kind() != "except_clause" {
					continue
				}
				body := spanOf(clause.Field("body")).start
				if body == 0 {
					if c := clause.NamedChildren(); len(c) > 0 {
						body = spanOf(c[len(c)-1]).start
					}
				}
				types := nodes(f, span{spanOf(clause).start, body}, func(x syntax.Node) bool {
					return x.Kind() == "type_identifier" || f.Language == "python" && x.Kind() == "identifier"
				})
				if len(types) == 0 || f.Language != "java" && f.Language != "python" {
					return true
				}
				for _, t := range types {
					if catchAll[t.Text()] || slices.ContainsFunc(lineage, func(a ancestor) bool { return lastName(a.name) == t.Text() }) {
						return true
					}
				}
			}
		}
	}
	return false
}
