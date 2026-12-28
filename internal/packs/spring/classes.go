package spring

import (
	"regexp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

const kindAnnotation reader.SymbolKind = "annotation"

// class is a type declared in the project.
type class struct {
	short     string // "Outer.Inner"
	qualified string
	file      string
	kind      reader.SymbolKind
	abstract  bool
	node      syntax.Node
	anns      annotations
	params    []string      // type parameters
	extends   []syntax.Node // superclass, or the interfaces of an interface
	supers    []syntax.Node // every supertype
	fields    []*field
	methods   []*method
}

type field struct {
	name        string
	typ, ident  syntax.Node
	init        syntax.Node
	node        syntax.Node
	anns        annotations
	static      bool
	final       bool
	isTransient bool
}

type method struct {
	name   string
	owner  *class
	node   syntax.Node
	anns   annotations
	ret    syntax.Node // zero for constructors
	params []param
}

type param struct {
	name string
	typ  syntax.Node
	node syntax.Node
	anns annotations
}

func (m *method) symbol() string { return m.owner.short + "." + m.name }

var declarationKinds = map[string]reader.SymbolKind{
	"class_declaration": reader.KindClass, "interface_declaration": reader.KindInterface,
	"record_declaration": reader.KindRecord, "enum_declaration": reader.KindEnum,
	"annotation_type_declaration": kindAnnotation,
}

// loadNames reads every type of the project once and records their names.
func (a *analysis) loadNames() []*class {
	a.loadClasses()
	all := a.declared
	a.names, a.declared = newTypeNames(all), nil
	return all
}

// loadClasses reads the types of the program being read, outside test sources.
func (a *analysis) loadClasses() {
	for _, path := range a.idx.Files() {
		f, ok := a.idx.File(path)
		if !ok || f.Language != syntax.Java || isTestPath(path) || !a.inScope(path) {
			continue
		}
		a.packages[f.Package] = true
		for _, n := range f.Tree.Root().NamedChildren() {
			a.addClass(f, n, "")
		}
	}
}

// testSources are the source sets of tests, which are not part of the API.
var testSources = regexp.MustCompile(`(^|/)src/(test|testFixtures|[^/]*Test)/`)

func isTestPath(p string) bool { return testSources.MatchString(p) }

// testClass matches the names that test classes carry wherever they are.
var testClass = regexp.MustCompile(`(Tests?|[a-z0-9]IT)$`)

func (a *analysis) addClass(f *reader.File, n syntax.Node, outer string) {
	kind, ok := declarationKinds[n.Kind()]
	if !ok {
		return
	}
	name := n.Field("name").Text()
	// Below the main sources a name says nothing: ABTest is a real type there.
	if testClass.MatchString(name) && !strings.Contains("/"+f.Path, "/src/main/") {
		return
	}
	c := &class{short: name, file: f.Path, kind: kind, node: n, anns: annotationsOf(n)}
	if outer != "" {
		c.short = outer + "." + name
	}
	c.qualified = c.short
	if f.Package != "" {
		c.qualified = f.Package + "." + c.short
	}
	c.abstract = slices.Contains(strings.Fields(child(n, "modifiers").Text()), "abstract")
	for _, p := range child(n, "type_parameters").NamedChildren() {
		if first := p.NamedChildren(); len(first) > 0 {
			c.params = append(c.params, first[0].Text())
		}
	}
	for _, s := range n.NamedChildren() {
		switch s.Kind() {
		case "superclass":
			c.extends = append(c.extends, s.NamedChildren()...)
			c.supers = append(c.supers, s.NamedChildren()...)
		case "super_interfaces":
			c.supers = append(c.supers, child(s, "type_list").NamedChildren()...)
		case "extends_interfaces":
			c.extends = append(c.extends, child(s, "type_list").NamedChildren()...)
			c.supers = append(c.supers, child(s, "type_list").NamedChildren()...)
		}
	}
	a.declared = append(a.declared, c)
	if _, dup := a.classes[c.qualified]; !dup {
		a.classes[c.qualified] = c
		a.ordered = append(a.ordered, c)
	}
	if kind == reader.KindRecord {
		for _, p := range parameters(n) {
			c.fields = append(c.fields, &field{name: p.name, typ: p.typ, ident: p.node.Field("name"), node: p.node, anns: p.anns, final: true})
		}
	}
	a.addMembers(f, c, n.Field("body").NamedChildren())
}

func (a *analysis) addMembers(f *reader.File, c *class, members []syntax.Node) {
	for _, m := range members {
		switch m.Kind() {
		case "method_declaration", "constructor_declaration":
			c.methods = append(c.methods, &method{
				name: m.Field("name").Text(), owner: c, node: m, anns: annotationsOf(m),
				ret: m.Field("type"), params: parameters(m),
			})
		case "field_declaration", "constant_declaration":
			mods := strings.Fields(child(m, "modifiers").Text())
			constant := m.Kind() == "constant_declaration"
			for _, d := range m.NamedChildren() {
				if d.Kind() == "variable_declarator" {
					c.fields = append(c.fields, &field{
						name: d.Field("name").Text(), typ: m.Field("type"), ident: d.Field("name"), init: d.Field("value"),
						node: m, anns: annotationsOf(m),
						static:      constant || slices.Contains(mods, "static"),
						final:       constant || slices.Contains(mods, "final"),
						isTransient: slices.Contains(mods, "transient"),
					})
				}
			}
		case "enum_body_declarations":
			a.addMembers(f, c, m.NamedChildren())
		default:
			a.addClass(f, m, c.short)
		}
	}
}

func parameters(n syntax.Node) []param {
	var out []param
	for _, p := range n.Field("parameters").NamedChildren() {
		switch p.Kind() {
		case "formal_parameter":
			out = append(out, param{name: p.Field("name").Text(), typ: p.Field("type"), node: p, anns: annotationsOf(p)})
		case "spread_parameter":
			var typ syntax.Node
			for _, c := range p.NamedChildren() {
				if c.Kind() != "modifiers" && c.Kind() != "variable_declarator" {
					typ = c
				}
			}
			out = append(out, param{name: child(p, "variable_declarator").Field("name").Text(), typ: typ, node: p, anns: annotationsOf(p)})
		}
	}
	return out
}
