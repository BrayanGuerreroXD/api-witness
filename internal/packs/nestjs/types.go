package nestjs

import (
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

const (
	typeEnum    = "enum"
	typeVoid    = "void"
	typeUnknown = "unknown"
)

// rtype is a resolved type.
type rtype struct {
	kind     string // a neutral scalar, array, map, ref, enum, void or unknown
	elem     *rtype
	class    *class
	args     []*rtype
	enum     []string
	numeric  bool // an enum of numbers
	enumRef  knowledge.SourceRef
	external string // the name of a type of a library
	from     string // the package or alias it is imported from
	nullable bool
	size     int // types named by a reference with arguments
}

// weight is how many types the name of t holds.
func (t *rtype) weight() int {
	if t.elem != nil {
		return 1 + t.elem.weight()
	}
	return max(1, t.size)
}

func scalar(kind string) *rtype { return &rtype{kind: kind} }

// annotation returns the type a ": T" node states.
func annotation(n syntax.Node) syntax.Node {
	if c := n.NamedChildren(); n.Kind() == "type_annotation" && len(c) > 0 {
		return c[0]
	}
	return syntax.Node{}
}

func (a *analysis) typeOf(file string, n syntax.Node, env map[string]*rtype, depth int) *rtype {
	if n.IsZero() || depth > 2*maxDepth {
		return scalar(typeUnknown)
	}
	if a.steps++; a.steps > maxSteps {
		a.limited("types", "Types are resolved up to a limit; the rest are not described.", "", a.ref(file, n, "types"))
		return scalar(typeUnknown)
	}
	switch n.Kind() {
	case "predefined_type":
		switch n.Text() {
		case "string", "number", "boolean", "object":
			return scalar(n.Text())
		case "void", "undefined", "never":
			return scalar(typeVoid)
		}
		return scalar(typeUnknown)
	case "type_identifier", "identifier", "nested_type_identifier", "member_expression":
		return a.named(file, n.Text(), nil, env, depth)
	case "generic_type":
		children := n.NamedChildren()
		var args []syntax.Node
		if len(children) > 1 {
			args = children[1].NamedChildren()
		}
		return a.generic(file, children[0].Text(), args, env, depth)
	case "array_type":
		return &rtype{kind: knowledge.TypeArray, elem: a.typeOf(file, n.NamedChildren()[0], env, depth+1)}
	case "union_type":
		return a.union(file, n, env, depth)
	case "literal_type":
		switch text := n.Text(); {
		case text == "null" || text == "undefined":
			return scalar(typeVoid)
		case strings.HasPrefix(text, "'") || strings.HasPrefix(text, "\""):
			return &rtype{kind: "string", enum: []string{unquote(text)}}
		case text == "true" || text == "false":
			return scalar("boolean")
		}
		return scalar("number")
	case "object_type":
		return scalar("object")
	case "parenthesized_type", "readonly_type":
		return a.typeOf(file, n.NamedChildren()[0], env, depth+1)
	}
	return scalar(typeUnknown)
}

func (a *analysis) union(file string, n syntax.Node, env map[string]*rtype, depth int) *rtype {
	var parts []*rtype
	var values []string
	nullable := false
	var collect func(syntax.Node)
	collect = func(u syntax.Node) {
		for _, c := range u.NamedChildren() {
			switch {
			case c.Kind() == "union_type":
				collect(c)
			case c.Text() == "null" || c.Text() == "undefined":
				nullable = nullable || c.Text() == "null"
			default:
				t := a.typeOf(file, c, env, depth+1)
				parts = append(parts, t)
				for _, v := range t.enum {
					if len(values) <= maxChoicesListed && !slices.Contains(values, v) {
						values = append(values, v)
					}
				}
			}
		}
	}
	collect(n)
	out := scalar(typeUnknown)
	switch {
	case len(parts) == 1:
		copied := *parts[0]
		out = &copied
	case len(parts) > 1 && len(values) <= maxChoicesListed && parts[0].kind == "string" &&
		!slices.ContainsFunc(parts, func(p *rtype) bool { return len(p.enum) == 0 }):
		out = &rtype{kind: "string", enum: values}
	}
	out.nullable = nullable
	return out
}

func (a *analysis) generic(file, name string, args []syntax.Node, env map[string]*rtype, depth int) *rtype {
	module, exported := a.origin(file, name)
	arg := func(i int) *rtype {
		if i < len(args) {
			return a.typeOf(file, args[i], env, depth+1)
		}
		return scalar(typeUnknown)
	}
	switch {
	case module != "" && module != "rxjs":
	case exported == "Promise" || exported == "Observable" || exported == "Readonly" || exported == "Required":
		return arg(0)
	case exported == "Array" || exported == "ReadonlyArray" || exported == "Set":
		return &rtype{kind: knowledge.TypeArray, elem: arg(0)}
	case exported == "Record" || exported == "Map":
		return &rtype{kind: knowledge.TypeMap, elem: arg(1)}
	case slices.Contains([]string{"Partial", "Omit", "Pick", "Exclude", "Extract", "ReturnType", "Awaited"}, exported):
		return &rtype{kind: typeUnknown, external: exported}
	}
	var bound []*rtype
	for i := range args {
		bound = append(bound, arg(i))
	}
	return a.named(file, name, bound, env, depth)
}

func (a *analysis) named(file, name string, args []*rtype, env map[string]*rtype, depth int) *rtype {
	if t, ok := env[name]; ok {
		return t
	}
	if c := a.resolve(file, name); c != nil {
		size := 1
		for _, arg := range args {
			size += arg.weight()
		}
		// A generic that repeats its argument doubles its name at each level.
		if size > maxTypeSize {
			args, size = nil, 1
		}
		return &rtype{kind: knowledge.TypeRef, class: c, args: args, size: size}
	}
	if s, ok := a.idx.Resolve(file, name); ok && s.Kind == reader.KindEnum {
		return a.enumType(s)
	}
	if at, n, ok := a.alias(file, name); ok {
		key := at + "#" + n.Field("name").Text()
		if len(args) == 0 {
			if t, known := a.aliasMemo[key]; known {
				return t
			}
			a.aliasMemo[key] = scalar(typeUnknown) // for an alias of itself
			t := a.typeOf(at, n.Field("value"), nil, depth+1)
			a.aliasMemo[key] = t
			return t
		}
		bound := map[string]*rtype{}
		for i, p := range childrenOfKind(n.Field("type_parameters"), "type_parameter") {
			if i < len(args) {
				bound[p.Field("name").Text()] = args[i]
			}
		}
		return a.typeOf(at, n.Field("value"), bound, depth+1)
	}
	module, exported := a.origin(file, name)
	switch {
	case module == "" && exported == "Date":
		return scalar("datetime")
	case module == "" && exported == "Object":
		return scalar("object")
	case module == "" && exported == "Buffer", module == "@nestjs/common" && exported == "StreamableFile":
		return scalar("binary")
	}
	return &rtype{kind: typeUnknown, external: exported, from: packageOf(module)}
}

// packageOf is the package or path alias of an import.
func packageOf(module string) string {
	parts := strings.Split(module, "/")
	if len(parts) > 1 && strings.HasPrefix(module, "@") {
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}

// alias finds "type Name = ..." in a file or in what it imports or exports
// again.
func (a *analysis) alias(file, name string) (string, syntax.Node, bool) {
	return a.aliasIn(file, name, map[string]bool{})
}

func (a *analysis) aliasIn(file, name string, seen map[string]bool) (string, syntax.Node, bool) {
	f, ok := a.idx.File(file)
	if !ok || f.Tree == nil || seen[file+"#"+name] || len(seen) > maxAliasSteps {
		return "", syntax.Node{}, false
	}
	seen[file+"#"+name] = true
	for _, n := range f.Tree.Root().NamedChildren() {
		if n.Kind() == "export_statement" {
			n = n.Field("declaration")
		}
		if n.Kind() == "type_alias_declaration" && n.Field("name").Text() == name {
			return file, n, true
		}
	}
	for _, imp := range f.Imports {
		if imp.Local == name {
			if target, ok := a.idx.Module(file, imp.Module); ok {
				return a.aliasIn(target, imp.Name, seen)
			}
			return "", syntax.Node{}, false
		}
	}
	for _, imp := range f.Imports {
		if !imp.Wildcard {
			continue
		}
		if target, ok := a.idx.Module(file, imp.Module); ok {
			if at, n, ok := a.aliasIn(target, name, seen); ok {
				return at, n, true
			}
		}
	}
	return "", syntax.Node{}, false
}

// maxAliasSteps bounds the search through files that export each other.
const maxAliasSteps = 200

// enumType reads the values of an enum.
func (a *analysis) enumType(s reader.Symbol) *rtype {
	out := &rtype{kind: typeEnum, enumRef: a.ref(s.File, s.Node, s.Name)}
	next := 0
	for _, c := range s.Node.Field("body").NamedChildren() {
		switch c.Kind() {
		case "property_identifier":
			out.enum = append(out.enum, strconv.Itoa(next))
			out.numeric, next = true, next+1
		case "enum_assignment":
			v := a.text(s.File, c.Field("value"), nil, 0)
			if !v.known {
				a.unsupported(s.Name, "The values of this enum are computed.", "", out.enumRef)
				return &rtype{kind: typeUnknown}
			}
			if n, err := strconv.Atoi(v.text); err == nil && c.Field("value").Kind() == "number" {
				out.numeric, next = true, n+1
			}
			out.enum = append(out.enum, v.text)
		}
	}
	return out
}

// neutral is the type name of the knowledge model.
func (a *analysis) neutral(t *rtype) string {
	switch t.kind {
	case typeEnum:
		if t.numeric {
			return "integer"
		}
		return "string"
	case knowledge.TypeArray, knowledge.TypeMap:
		return t.kind + "<" + a.neutral(t.elem) + ">"
	case knowledge.TypeRef:
		return "ref:" + a.typeName(t)
	case typeVoid:
		return typeUnknown
	}
	return t.kind
}

// typeName is the name of a schema, with its type arguments.
func (a *analysis) typeName(t *rtype) string {
	switch {
	case t.class != nil:
		name := a.schemaName(t.class)
		if len(t.args) > 0 {
			var args []string
			for _, arg := range t.args {
				args = append(args, a.typeName(arg))
			}
			name += "<" + strings.Join(args, ",") + ">"
		}
		return name
	case t.elem != nil:
		return t.kind + "<" + a.typeName(t.elem) + ">"
	}
	return a.neutral(t)
}

func (a *analysis) schemaOf(t *rtype) string {
	switch {
	case t.class != nil:
		return a.typeName(t)
	case t.elem != nil:
		return a.schemaOf(t.elem)
	}
	return ""
}

func enumOf(t *rtype) []string {
	if t.kind == knowledge.TypeArray {
		t = t.elem
	}
	return t.enum
}
