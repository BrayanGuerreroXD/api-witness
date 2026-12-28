package investigate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

// target is what a name of a trace stands for: the declarations that share one
// qualified name in one file, or a known library exception.
type target struct {
	qualified string
	decls     []reader.Symbol
	external  string // set for a library exception the index does not hold
}

func (t target) first() reader.Symbol {
	if len(t.decls) == 0 {
		return reader.Symbol{}
	}
	return t.decls[0]
}

func (t target) same(o target) bool {
	return t.external == o.external && t.qualified == o.qualified && t.first().File == o.first().File
}

// runs reports whether a target is code that can call, throw and return.
func (t target) runs() bool { return len(t.decls) > 0 && isCode(t.first()) }

func isCode(s reader.Symbol) bool {
	return s.Kind == reader.KindMethod || s.Kind == reader.KindFunction
}

func isType(s reader.Symbol) bool {
	switch s.Kind {
	case reader.KindClass, reader.KindInterface, reader.KindRecord, reader.KindEnum:
		return true
	}
	return false
}

// codebase is the index seen by name.
type codebase struct {
	index   SourceIndex
	symbols []reader.Symbol
	byName  map[string][]reader.Symbol // by qualified name
}

func newCodebase(index SourceIndex) *codebase {
	p := &codebase{index: index, byName: map[string][]reader.Symbol{}}
	for _, path := range index.Files() {
		f, ok := index.File(path)
		if !ok || testSource.MatchString(path) {
			continue
		}
		for _, s := range f.Symbols {
			p.symbols = append(p.symbols, s)
			p.byName[s.Qualified] = append(p.byName[s.Qualified], s)
		}
	}
	return p
}

// lookup finds the one symbol a name of a trace means, written in full or from
// any of its enclosing names.
func (p *codebase) lookup(name string) (target, error) {
	var found []reader.Symbol
	exact := p.byName[name]
	if len(exact) > 0 {
		found = exact
	} else {
		for _, s := range p.symbols {
			if strings.HasSuffix(s.Qualified, "."+name) || strings.HasSuffix(s.Qualified, "#"+name) {
				found = append(found, s)
			}
		}
	}
	if len(found) == 0 {
		if _, ok := externalThrowables[name]; ok {
			return target{qualified: name, external: name}, nil
		}
		return target{}, fmt.Errorf("no symbol %q is in the index; use a name the index holds", short(name))
	}
	if slices.ContainsFunc(found, func(s reader.Symbol) bool {
		return s.Qualified != found[0].Qualified || s.File != found[0].File
	}) {
		return target{}, fmt.Errorf("%q names several symbols; write its qualified name", short(name))
	}
	if len(found) > 1 {
		return target{}, fmt.Errorf("%q is declared several times, as overloads are, so which one is meant "+
			"cannot be checked", short(name))
	}
	return target{qualified: found[0].Qualified, decls: found}, nil
}

// resolveType returns the type a name written in a file refers to.
func (p *codebase) resolveType(file, name string) (reader.Symbol, bool) {
	s, ok := p.index.Resolve(file, name)
	return s, ok && isType(s)
}

func (p *codebase) owner(s reader.Symbol) (reader.Symbol, bool) {
	for _, o := range p.byName[s.Owner] {
		if o.File == s.File && isType(o) {
			return o, true
		}
	}
	return reader.Symbol{}, false
}

// ancestor is a type and its distance from where the search began. A library
// supertype has only a name.
type ancestor struct {
	name     string // qualified, or as written for a library type
	symbol   reader.Symbol
	distance int
}

// lineage returns a type and its supertypes, nearest first.
func (p *codebase) lineage(s reader.Symbol) []ancestor {
	out := []ancestor{{name: s.Qualified, symbol: s}}
	seen := map[string]bool{s.Qualified: true}
	for i := 0; i < len(out); i++ {
		from := out[i]
		for _, written := range from.symbol.Supertypes {
			next := ancestor{name: written, distance: from.distance + 1}
			if super, ok := p.resolveType(from.symbol.File, written); ok {
				next.name, next.symbol = super.Qualified, super
			}
			if !seen[next.name] {
				seen[next.name] = true
				out = append(out, next)
			}
		}
	}
	return out
}

// declaring returns the qualified name of the type that declares a method for a
// value of type t: t itself or its nearest supertype that does.
func (p *codebase) declaring(t reader.Symbol, method string) string {
	for _, a := range p.lineage(t) {
		if len(p.byName[a.name+"."+method]) > 0 {
			return a.name
		}
	}
	return ""
}

// imports reports whether a file brings local in from one of the modules.
func imports(f *reader.File, local string, modules ...string) bool {
	return slices.ContainsFunc(f.Imports, func(i reader.Import) bool {
		return i.Local == local && slices.Contains(modules, i.Module)
	})
}
