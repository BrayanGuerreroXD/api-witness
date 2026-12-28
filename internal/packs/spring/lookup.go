package spring

import (
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/reader"
)

// resolve finds the project type a name refers to in a file.
func (a *analysis) resolve(file, name string) *class {
	if i := strings.IndexAny(name, "<["); i >= 0 {
		name = name[:i]
	}
	if name == "" {
		return nil
	}
	if s, ok := a.idx.Resolve(file, name); ok {
		if c := a.classes[s.Qualified]; c != nil {
			return c
		}
	}
	// Annotation types are not symbols of the index.
	f, ok := a.idx.File(file)
	if !ok {
		return nil
	}
	for _, imp := range f.Imports {
		switch {
		case imp.Wildcard:
			if c := a.classes[imp.Module+"."+name]; c != nil {
				return c
			}
		case imp.Local == name:
			return a.classes[imp.Module+"."+imp.Name]
		}
	}
	if c := a.classes[f.Package+"."+name]; c != nil {
		return c
	}
	return a.classes[name]
}

// importOf returns the package an explicitly imported name comes from.
func (a *analysis) importOf(file, name string) string {
	f, ok := a.idx.File(file)
	if !ok {
		return ""
	}
	for _, imp := range f.Imports {
		if imp.Local == name {
			return imp.Module
		}
	}
	return ""
}

// parents returns the project types a type extends or implements.
func (a *analysis) parents(c *class) []*class {
	var out []*class
	for _, s := range c.supers {
		if p := a.resolve(c.file, s.Text()); p != nil {
			out = append(out, p)
		}
	}
	return out
}

// lineage returns a type and its project supertypes, nearest first.
func (a *analysis) lineage(c *class) []*class {
	seen := map[*class]bool{c: true}
	out := []*class{c}
	for i := 0; i < len(out); i++ {
		for _, p := range a.parents(out[i]) {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// methodsNamed returns the methods of a type with a name, looking at
// supertypes only when the type has none. A negative count matches any.
func (a *analysis) methodsNamed(c *class, name string, args int) []*method {
	for _, t := range a.lineage(c) {
		var named, exact []*method
		for _, m := range t.methods {
			if m.name != name || m.ret.IsZero() || m.node.Field("body").IsZero() {
				continue
			}
			named = append(named, m)
			if len(m.params) == args {
				exact = append(exact, m)
			}
		}
		if len(exact) > 0 {
			return exact
		}
		if len(named) > 0 {
			return named
		}
	}
	return nil
}

// fieldOf returns a field of a type or of a superclass.
func (a *analysis) fieldOf(c *class, name string) (*field, *class) {
	for _, t := range a.lineage(c) {
		for _, f := range t.fields {
			if f.name == name {
				return f, t
			}
		}
	}
	return nil, nil
}

// implementations returns the concrete project types behind a type.
func (a *analysis) implementations(c *class) []*class {
	var out []*class
	if c.kind == reader.KindClass && !c.abstract {
		out = append(out, c)
	}
	for _, s := range a.idx.Implementations(c.qualified) {
		if impl := a.classes[s.Qualified]; impl != nil && impl != c {
			out = append(out, impl)
		}
	}
	return out
}

// typeName is the simple name of a type, qualified when several share it.
func (a *analysis) typeName(c *class) string {
	for _, other := range a.ordered {
		if other != c && other.short == c.short && other.kind != kindAnnotation {
			return c.qualified
		}
	}
	return c.short
}

// stereotyped reports whether a type carries one of the annotations, directly
// or through an annotation of the project.
func (a *analysis) stereotyped(c *class, names ...string) bool {
	if c.anns.has(names...) {
		return true
	}
	for _, an := range c.anns {
		if meta := a.resolve(c.file, an.full); meta != nil && meta.kind == kindAnnotation && meta.anns.has(names...) {
			return true
		}
	}
	return false
}
