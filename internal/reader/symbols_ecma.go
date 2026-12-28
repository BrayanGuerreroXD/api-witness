package reader

import (
	"path"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

func (x extraction) ecma(root syntax.Node) {
	x.file.Package = strings.TrimSuffix(x.file.Path, path.Ext(x.file.Path))
	for _, n := range root.NamedChildren() {
		switch n.Kind() {
		case "import_statement":
			x.ecmaImport(n)
		case "export_statement":
			x.ecmaExport(n)
		case "expression_statement":
			x.commonExport(childOfKind(n, "assignment_expression"))
		default:
			x.ecmaDeclaration(n)
		}
	}
}

func (x extraction) importName(local, module, name string) {
	x.file.Imports = append(x.file.Imports, Import{Local: local, Module: module, Name: name})
}

func (x extraction) ecmaImport(n syntax.Node) {
	module := unquote(n.Field("source").Text())
	for _, c := range childOfKind(n, "import_clause").NamedChildren() {
		switch c.Kind() {
		case "identifier":
			x.importName(c.Text(), module, "default")
		case "namespace_import":
			x.importName(childOfKind(c, "identifier").Text(), module, "")
		case "named_imports":
			for _, s := range c.NamedChildren() {
				if s.Kind() != "import_specifier" {
					continue
				}
				name := s.Field("name").Text()
				local := s.Field("alias").Text()
				if local == "" {
					local = name
				}
				x.importName(local, module, unquote(name))
			}
		}
	}
}

func (x extraction) ecmaExport(n syntax.Node) {
	module := unquote(n.Field("source").Text())
	isDefault := !childOfKind(n, "default").IsZero()
	if declaration := n.Field("declaration"); !declaration.IsZero() {
		before := len(x.file.Symbols)
		x.ecmaDeclaration(declaration)
		if isDefault && len(x.file.Symbols) > before {
			x.file.Default = x.file.Symbols[before].Name
		}
		return
	}
	if value := n.Field("value"); isDefault && value.Kind() == "identifier" {
		x.file.Default = value.Text()
		return
	}
	clause := childOfKind(n, "export_clause")
	for _, s := range clause.NamedChildren() {
		name := s.Field("name").Text()
		local := s.Field("alias").Text()
		if local == "" {
			local = name
		}
		switch {
		case local == "default" && module == "":
			x.file.Default = name
		case module != "" || local != name:
			x.file.Imports = append(x.file.Imports, Import{Local: local, Module: module, Name: name, Reexport: true})
		}
	}
	if clause.IsZero() && module != "" {
		// "export * from" or "export * as ns from".
		alias := childOfKind(childOfKind(n, "namespace_export"), "identifier").Text()
		x.file.Imports = append(x.file.Imports,
			Import{Local: alias, Module: module, Wildcard: alias == "", Reexport: true})
	}
}

// commonExport records "module.exports = x" and "exports.name = x".
func (x extraction) commonExport(n syntax.Node) {
	left, right := n.Field("left").Text(), n.Field("right")
	switch {
	case left == "module.exports" && right.Kind() == "identifier":
		x.file.Default = right.Text()
	case strings.HasPrefix(left, "exports.") || strings.HasPrefix(left, "module.exports."):
		name := left[strings.LastIndex(left, ".")+1:]
		if right.Kind() == "identifier" && right.Text() != name {
			x.file.Imports = append(x.file.Imports, Import{Local: name, Name: right.Text(), Reexport: true})
		}
	}
}

func (x extraction) ecmaDeclaration(n syntax.Node) {
	name := n.Field("name").Text()
	switch n.Kind() {
	case "class_declaration", "abstract_class_declaration", "class":
		x.ecmaClass(n)
	case "interface_declaration":
		s := Symbol{Name: name, Kind: KindInterface, Node: n}
		for _, t := range childOfKind(n, "extends_type_clause").NamedChildren() {
			s.Supertypes = append(s.Supertypes, t.Text())
		}
		added := x.add(nil, s)
		for _, c := range n.Field("body").NamedChildren() {
			x.ecmaMember(added, c)
		}
	case "enum_declaration":
		added := x.add(nil, Symbol{Name: name, Kind: KindEnum, Node: n})
		for _, c := range n.Field("body").NamedChildren() {
			member := c
			if c.Kind() == "enum_assignment" {
				member = c.Field("name")
			}
			x.add(added, Symbol{Name: unquote(member.Text()), Kind: KindConstant, Node: c})
		}
	case "function_declaration", "generator_function_declaration":
		x.add(nil, Symbol{Name: name, Kind: KindFunction, Node: n, TypeName: typeText(n.Field("return_type"))})
	case "lexical_declaration", "variable_declaration":
		kind := KindVariable
		if !childOfKind(n, "const").IsZero() {
			kind = KindConstant
		}
		for _, d := range n.NamedChildren() {
			if d.Kind() == "variable_declarator" {
				x.ecmaVariable(d, kind)
			}
		}
	}
}

func (x extraction) ecmaVariable(d syntax.Node, kind SymbolKind) {
	name, value := d.Field("name"), d.Field("value")
	module := requiredModule(value)
	switch {
	case module != "" && name.Kind() == "identifier":
		x.importName(name.Text(), module, "")
	case module != "" && name.Kind() == "object_pattern":
		for _, p := range name.NamedChildren() {
			switch p.Kind() {
			case "shorthand_property_identifier_pattern":
				x.importName(p.Text(), module, p.Text())
			case "pair_pattern":
				x.importName(p.Field("value").Text(), module, p.Field("key").Text())
			}
		}
	case name.Kind() == "identifier":
		s := Symbol{Name: name.Text(), Kind: kind, Node: d, TypeName: ecmaType(d)}
		switch value.Kind() {
		case "arrow_function", "function_expression", "function":
			s.Kind, s.TypeName = KindFunction, typeText(value.Field("return_type"))
		}
		x.add(nil, s)
	}
}

// requiredModule returns the specifier of a "require('x')" call.
func requiredModule(n syntax.Node) string {
	if n.Kind() != "call_expression" || n.Field("function").Text() != "require" {
		return ""
	}
	return unquote(childOfKind(n.Field("arguments"), "string").Text())
}

// ecmaType returns the annotation of a declaration, else the name of what is
// constructed or called to build its value.
func ecmaType(n syntax.Node) string {
	if t := n.Field("type"); !t.IsZero() {
		return typeText(t)
	}
	switch value := n.Field("value"); value.Kind() {
	case "new_expression":
		return value.Field("constructor").Text()
	case "call_expression":
		return value.Field("function").Text()
	}
	return ""
}

func (x extraction) ecmaClass(n syntax.Node) {
	s := Symbol{Name: n.Field("name").Text(), Kind: KindClass, Node: n,
		Abstract: n.Kind() == "abstract_class_declaration"}
	for _, c := range childOfKind(n, "class_heritage").NamedChildren() {
		switch c.Kind() {
		case "extends_clause":
			s.Supertypes = append(s.Supertypes, c.Field("value").Text())
		case "implements_clause":
			for _, t := range c.NamedChildren() {
				s.Supertypes = append(s.Supertypes, t.Text())
			}
		default: // JavaScript puts the expression directly in the heritage
			s.Supertypes = append(s.Supertypes, c.Text())
		}
	}
	added := x.add(nil, s)
	for _, c := range n.Field("body").NamedChildren() {
		x.ecmaMember(added, c)
	}
}

func (x extraction) ecmaMember(owner *Symbol, n syntax.Node) {
	name := n.Field("name")
	if name.IsZero() {
		name = n.Field("property") // JavaScript class fields
	}
	switch n.Kind() {
	case "method_definition", "method_signature", "abstract_method_signature":
		x.add(owner, Symbol{Name: name.Text(), Kind: KindMethod, Node: n, TypeName: typeText(n.Field("return_type"))})
		if name.Text() == "constructor" {
			x.parameterProperties(owner, n)
		}
	case "public_field_definition", "field_definition", "property_signature":
		x.add(owner, Symbol{Name: name.Text(), Kind: KindField, Node: n, TypeName: ecmaType(n)})
	}
}

// parameterProperties records the constructor parameters that declare a field,
// such as "private readonly users: UsersService".
func (x extraction) parameterProperties(owner *Symbol, constructor syntax.Node) {
	for _, p := range constructor.Field("parameters").NamedChildren() {
		if childOfKind(p, "accessibility_modifier", "readonly").IsZero() {
			continue
		}
		x.add(owner, Symbol{Name: p.Field("pattern").Text(), Kind: KindField, Node: p, TypeName: typeText(p.Field("type"))})
	}
}
