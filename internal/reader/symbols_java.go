package reader

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

var javaTypes = map[string]SymbolKind{
	"class_declaration":     KindClass,
	"interface_declaration": KindInterface,
	"record_declaration":    KindRecord,
	"enum_declaration":      KindEnum,
}

func (x extraction) java(root syntax.Node) {
	for _, n := range root.NamedChildren() {
		switch n.Kind() {
		case "package_declaration":
			x.file.Package = childOfKind(n, "scoped_identifier", "identifier").Text()
		case "import_declaration":
			x.javaImport(n)
		default:
			x.javaMember(nil, n)
		}
	}
}

func (x extraction) javaImport(n syntax.Node) {
	name := childOfKind(n, "scoped_identifier", "identifier").Text()
	if name == "" {
		return
	}
	if !childOfKind(n, "asterisk").IsZero() {
		x.file.Imports = append(x.file.Imports, Import{Module: name, Wildcard: true})
		return
	}
	imp := Import{Local: name, Name: name}
	if i := strings.LastIndex(name, "."); i >= 0 {
		imp = Import{Local: name[i+1:], Module: name[:i], Name: name[i+1:]}
	}
	x.file.Imports = append(x.file.Imports, imp)
}

// javaMember records a type or a member of the type owner.
func (x extraction) javaMember(owner *Symbol, n syntax.Node) {
	if kind, ok := javaTypes[n.Kind()]; ok {
		x.javaType(owner, n, kind)
		return
	}
	switch n.Kind() {
	case "method_declaration":
		x.add(owner, Symbol{Name: n.Field("name").Text(), Kind: KindMethod, Node: n, TypeName: n.Field("type").Text()})
	case "field_declaration", "constant_declaration":
		kind := KindField
		modifiers := strings.Fields(childOfKind(n, "modifiers").Text())
		if n.Kind() == "constant_declaration" ||
			slices.Contains(modifiers, "static") && slices.Contains(modifiers, "final") {
			kind = KindConstant
		}
		for _, c := range n.NamedChildren() {
			if c.Kind() == "variable_declarator" {
				x.add(owner, Symbol{Name: c.Field("name").Text(), Kind: kind, Node: n, TypeName: n.Field("type").Text()})
			}
		}
	case "enum_constant":
		x.add(owner, Symbol{Name: n.Field("name").Text(), Kind: KindConstant, Node: n})
	case "enum_body_declarations":
		for _, c := range n.NamedChildren() {
			x.javaMember(owner, c)
		}
	}
}

func (x extraction) javaType(owner *Symbol, n syntax.Node, kind SymbolKind) {
	s := Symbol{Name: n.Field("name").Text(), Kind: kind, Node: n}
	s.Abstract = slices.Contains(strings.Fields(childOfKind(n, "modifiers").Text()), "abstract")
	for _, c := range n.NamedChildren() {
		switch c.Kind() {
		case "superclass":
			for _, t := range c.NamedChildren() {
				s.Supertypes = append(s.Supertypes, t.Text())
			}
		case "super_interfaces", "extends_interfaces":
			for _, t := range childOfKind(c, "type_list").NamedChildren() {
				s.Supertypes = append(s.Supertypes, t.Text())
			}
		}
	}
	added := x.add(owner, s)
	if kind == KindRecord {
		for _, p := range n.Field("parameters").NamedChildren() {
			if p.Kind() == "formal_parameter" {
				x.add(added, Symbol{Name: p.Field("name").Text(), Kind: KindField, Node: p, TypeName: p.Field("type").Text()})
			}
		}
	}
	for _, c := range n.Field("body").NamedChildren() {
		x.javaMember(added, c)
	}
}
