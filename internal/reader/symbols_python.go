package reader

import (
	"path"
	"strings"
	"unicode"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

func (x extraction) python(root syntax.Node) {
	module := strings.TrimSuffix(x.file.Path, path.Ext(x.file.Path))
	if module == "__init__" {
		module = ""
	}
	x.file.Package = strings.ReplaceAll(strings.TrimSuffix(module, "/__init__"), "/", ".")
	x.pythonImports(root)
	for _, n := range root.NamedChildren() {
		x.pythonStatement(nil, n)
	}
}

// pythonImports records every import, including those inside blocks and
// functions.
func (x extraction) pythonImports(n syntax.Node) {
	switch n.Kind() {
	case "import_statement":
		for _, c := range n.NamedChildren() {
			switch c.Kind() {
			case "dotted_name":
				x.file.Imports = append(x.file.Imports, Import{Local: c.Text(), Module: c.Text()})
			case "aliased_import":
				x.file.Imports = append(x.file.Imports,
					Import{Local: c.Field("alias").Text(), Module: c.Field("name").Text()})
			}
		}
	case "import_from_statement":
		from := n.Field("module_name")
		module := from.Text()
		for _, c := range n.NamedChildren() {
			if c.Range() == from.Range() {
				continue
			}
			switch c.Kind() {
			case "dotted_name":
				x.file.Imports = append(x.file.Imports, Import{Local: c.Text(), Module: module, Name: c.Text()})
			case "aliased_import":
				x.file.Imports = append(x.file.Imports,
					Import{Local: c.Field("alias").Text(), Module: module, Name: c.Field("name").Text()})
			case "wildcard_import":
				x.file.Imports = append(x.file.Imports, Import{Module: module, Wildcard: true})
			}
		}
	default:
		for _, c := range n.NamedChildren() {
			x.pythonImports(c)
		}
	}
}

// pythonStatement records a declaration of the module, or of the class owner.
func (x extraction) pythonStatement(owner *Symbol, n syntax.Node) {
	if n.Kind() == "decorated_definition" {
		n = n.Field("definition")
	}
	switch n.Kind() {
	case "class_definition":
		s := Symbol{Name: n.Field("name").Text(), Kind: KindClass, Node: n}
		for _, base := range n.Field("superclasses").NamedChildren() {
			if base.Kind() == "keyword_argument" {
				continue
			}
			s.Supertypes = append(s.Supertypes, base.Text())
			if strings.HasSuffix(base.Text(), "Enum") {
				s.Kind = KindEnum
			}
		}
		added := x.add(owner, s)
		for _, c := range n.Field("body").NamedChildren() {
			x.pythonStatement(added, c)
		}
	case "function_definition":
		kind := KindFunction
		if owner != nil {
			kind = KindMethod
		}
		name := n.Field("name").Text()
		x.add(owner, Symbol{Name: name, Kind: kind, Node: n, TypeName: n.Field("return_type").Text()})
		if owner != nil && name == "__init__" {
			x.pythonAttributes(owner, n)
		}
	case "expression_statement":
		for _, c := range n.NamedChildren() {
			x.pythonStatement(owner, c)
		}
	case "assignment":
		left := n.Field("left")
		if left.Kind() != "identifier" {
			return
		}
		s := Symbol{Name: left.Text(), Kind: KindVariable, Node: n, TypeName: pythonType(n, nil)}
		switch {
		case owner != nil && owner.Kind == KindEnum:
			s.Kind = KindConstant
		case owner != nil:
			s.Kind = KindField
		case isConstantName(s.Name):
			s.Kind = KindConstant
		}
		x.add(owner, s)
	}
}

// pythonAttributes records the "self.name = value" fields set by __init__.
func (x extraction) pythonAttributes(owner *Symbol, init syntax.Node) {
	params := map[string]string{}
	for _, p := range init.Field("parameters").NamedChildren() {
		name := p.Field("name")
		if name.IsZero() {
			name = childOfKind(p, "identifier")
		}
		params[name.Text()] = p.Field("type").Text()
	}
	seen := map[string]bool{}
	for _, c := range x.file.Symbols {
		if c.Owner == owner.Qualified {
			seen[c.Name] = true
		}
	}
	for _, statement := range init.Field("body").NamedChildren() {
		n := statement
		if n.Kind() == "expression_statement" {
			n = childOfKind(n, "assignment")
		}
		left := n.Field("left")
		name := left.Field("attribute").Text()
		if left.Field("object").Text() != "self" || seen[name] {
			continue
		}
		seen[name] = true
		x.add(owner, Symbol{Name: name, Kind: KindField, Node: n, TypeName: pythonType(n, params)})
	}
}

// pythonType returns the annotation of an assignment, else the type of the
// parameter assigned, else the name of what is called.
func pythonType(n syntax.Node, params map[string]string) string {
	if t := n.Field("type"); !t.IsZero() {
		return t.Text()
	}
	right := n.Field("right")
	switch right.Kind() {
	case "call":
		return right.Field("function").Text()
	case "identifier":
		return params[right.Text()]
	}
	return ""
}

func isConstantName(name string) bool {
	return strings.IndexFunc(name, unicode.IsUpper) >= 0 && strings.IndexFunc(name, unicode.IsLower) < 0
}
