package spring

import "slices"

// typeNames records where each type name is declared, across every program, so
// that a name means one type in all the facts.
type typeNames struct {
	short, qualified map[string][]string // files that declare it
}

func newTypeNames(all []*class) typeNames {
	n := typeNames{short: map[string][]string{}, qualified: map[string][]string{}}
	add := func(m map[string][]string, name, file string) {
		if !slices.Contains(m[name], file) {
			m[name] = append(m[name], file)
		}
	}
	for _, c := range all {
		if c.kind != kindAnnotation {
			add(n.short, c.short, c.file)
			add(n.qualified, c.qualified, c.file)
		}
	}
	return n
}

// typeName is the simple name of a type, qualified when several share it, and
// followed by the module when the qualified name is shared too.
func (a *analysis) typeName(c *class) string {
	switch {
	case len(a.names.short[c.short]) <= 1:
		return c.short
	case len(a.names.qualified[c.qualified]) <= 1:
		return c.qualified
	default:
		return c.qualified + "@" + moduleName(a.module(c.file))
	}
}
