package investigate

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// call is one call or construction of the code.
type call struct {
	node     syntax.Node
	receiver syntax.Node // zero for a bare call
	name     string
	nameAt   int
	argsAt   int
	creates  bool // "new X(...)"
}

func asCall(n syntax.Node) (call, bool) {
	c := call{node: n}
	var name syntax.Node
	switch n.Kind() {
	case "method_invocation":
		c.receiver, name = n.Field("object"), n.Field("name")
	case "object_creation_expression":
		name, c.creates = n.Field("type"), true
	case "new_expression":
		name, c.creates = n.Field("constructor"), true
	case "call_expression", "call":
		name = n.Field("function")
		switch name.Kind() {
		case "member_expression":
			c.receiver, name = name.Field("object"), name.Field("property")
		case "attribute":
			c.receiver, name = name.Field("object"), name.Field("attribute")
		}
	default:
		return c, false
	}
	args := n.Field("arguments")
	if name.IsZero() || args.IsZero() {
		return c, false
	}
	c.name, c.nameAt, c.argsAt = name.Text(), spanOf(name).start, spanOf(args).start
	if i := strings.IndexByte(c.name, '<'); i >= 0 {
		c.name = c.name[:i]
	}
	return c, true
}

// quoted reports whether the quote holds the callee and its parenthesis.
func (c call) quoted(q span) bool { return c.nameAt >= q.start && c.argsAt < q.end }

// ownCode reports whether a node runs as part of the declaration, and not of a
// function or class declared inside it.
func ownCode(n syntax.Node, s reader.Symbol) bool {
	own := spanOf(s.Node)
	for p := n.Parent(); !p.IsZero() && own.holds(spanOf(p)) && spanOf(p) != own; p = p.Parent() {
		switch p.Kind() {
		case "class_body", "class_declaration", "class_definition", "function_declaration",
			"function_definition", "method_declaration", "method_definition":
			return false
		}
	}
	return true
}

// bindingType returns the types bound to a name by the parameters and locals of
// a declaration. An unreadable binding yields an empty type.
func bindingTypes(f *reader.File, decl span, name string) []string {
	var out []string
	for _, n := range nodes(f, decl, isBindable) {
		if n.Text() != name {
			continue
		}
		parent := n.Parent()
		is := func(field string) bool { return spanOf(parent.Field(field)) == spanOf(n) }
		switch parent.Kind() {
		case "instanceof_expression":
			if is("name") {
				out = append(out, parent.Field("right").Text())
			}
		case "type_pattern", "record_pattern_component", "object_pattern", "array_pattern", "rest_pattern",
			"pair_pattern", "object_assignment_pattern", "assignment_pattern", "pattern_list", "tuple_pattern",
			"list_pattern", "list_splat_pattern", "dictionary_splat_pattern", "named_expression", "catch_clause":
			out = append(out, "")
		case "function_definition", "function_declaration":
			if is("name") && spanOf(parent) != decl {
				out = append(out, "")
			}
		case "formal_parameter", "enhanced_for_statement", "resource":
			if is("name") {
				out = append(out, parent.Field("type").Text())
			}
		case "variable_declarator":
			if !is("name") {
				continue
			}
			if t := parent.Parent().Field("type"); !t.IsZero() {
				out = append(out, t.Text())
			} else if t := parent.Field("type"); !t.IsZero() {
				out = append(out, typeName(t))
			} else {
				out = append(out, parent.Field("value").Field("constructor").Text())
			}
		case "required_parameter", "optional_parameter":
			if is("pattern") {
				out = append(out, typeName(parent.Field("type")))
			}
		case "typed_parameter", "typed_default_parameter":
			out = append(out, parent.Field("type").Text())
		case "assignment":
			if is("left") {
				out = append(out, pythonBinding(parent))
			}
		case "for_statement", "for_in_clause", "for_in_statement":
			if is("left") {
				out = append(out, "")
			}
		case "lambda_expression", "inferred_parameters", "lambda_parameters", "parameters",
			"arrow_function", "catch_formal_parameter", "as_pattern_target", "default_parameter":
			if !is("body") {
				out = append(out, "")
			}
		}
	}
	return out
}

// isBindable reports whether a node may introduce or use a local name.
func isBindable(n syntax.Node) bool {
	return isName(n) || n.Kind() == "shorthand_property_identifier_pattern"
}

func typeName(n syntax.Node) string { return strings.TrimSpace(strings.TrimPrefix(n.Text(), ":")) }

func pythonBinding(assignment syntax.Node) string {
	if t := assignment.Field("type"); !t.IsZero() {
		return t.Text()
	}
	return assignment.Field("right").Field("function").Text()
}

// memberType returns the declared type of a field of a type or its supertypes.
func (p *codebase) memberType(t reader.Symbol, name string) (reader.Symbol, bool) {
	for _, a := range p.lineage(t) {
		for _, s := range p.byName[a.name+"."+name] {
			if s.Kind == reader.KindField || s.Kind == reader.KindConstant {
				return p.resolveType(s.File, s.TypeName)
			}
		}
	}
	return reader.Symbol{}, false
}

// reaches reports whether a call made in the declaration from, of file f, can
// be shown to run the symbol to. A receiver whose type is unknown, or another
// than the declaring type of the method, does not: going from an interface to
// an implementation needs its own "implements" step.
func (p *codebase) reaches(f *reader.File, from reader.Symbol, c call, to reader.Symbol) bool {
	decl, _ := declaration(from)
	named := func(name string) bool {
		s, ok := p.index.Resolve(f.Path, name)
		return ok && s.Qualified == to.Qualified && s.File == to.File
	}
	if isType(to) {
		java := c.node.Kind() == "object_creation_expression"
		return c.receiver.IsZero() && (c.creates || f.Language == "python" && !java) && named(c.name)
	}
	if c.creates || c.name != to.Name {
		return false
	}
	owner, hasOwner := p.owner(from)
	declares := func(t reader.Symbol) bool { return p.declaring(t, c.name) == to.Owner }
	r := c.receiver
	if r.IsZero() {
		if to.Owner == "" {
			return len(bindingTypes(f, decl, c.name)) == 0 && named(c.name)
		}
		return f.Language == "java" && hasOwner && declares(owner)
	}
	switch r.Text() {
	case "this", "self":
		return hasOwner && declares(owner)
	case "super":
		lineage := p.lineage(owner)
		return hasOwner && len(lineage) > 1 && lineage[1].symbol.Name != "" && declares(lineage[1].symbol)
	}
	// "this.field.method()" or "self.field.method()".
	object, field := r.Field("object"), r.Field("property")
	if field.IsZero() {
		field = r.Field("field")
	}
	if field.IsZero() {
		field = r.Field("attribute")
	}
	if self := object.Text(); self == "this" || self == "self" {
		t, ok := p.memberType(owner, field.Text())
		return hasOwner && ok && declares(t)
	}
	if r.Kind() != "identifier" {
		return false
	}
	name := r.Text()
	if bound := bindingTypes(f, decl, name); len(bound) > 0 {
		return !slices.ContainsFunc(bound, func(written string) bool {
			t, ok := p.resolveType(f.Path, written)
			return written == "" || !ok || !declares(t)
		})
	}
	// In Java a bare name may be a field, also an inherited one.
	if hasOwner && f.Language == "java" && slices.ContainsFunc(p.lineage(owner), func(a ancestor) bool {
		return len(p.byName[a.name+"."+name]) > 0
	}) {
		t, ok := p.memberType(owner, name)
		return ok && declares(t)
	}
	if s, ok := p.index.Resolve(f.Path, name); ok {
		if isType(s) {
			return declares(s)
		}
		// Another class's member of the same file is not what the name means.
		if s.Owner != "" && !slices.ContainsFunc(f.Imports, func(i reader.Import) bool { return i.Local == name }) {
			return false
		}
		t, ok := p.resolveType(s.File, s.TypeName)
		return ok && declares(t)
	}
	return to.Owner == "" && named(name+"."+c.name) // a module function
}
