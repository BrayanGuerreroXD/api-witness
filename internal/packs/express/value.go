package express

import (
	"slices"
	"strconv"
	"strings"
)

// The kinds of a value.
type kind int

const (
	vUnknown kind = iota
	vString
	vNumber
	vBool
	vObject
	vArray
	vFunc
	vClass
	vInstance
	vRouter
	vSchema
	vModule
	vLib // something of a library: name is "package" or "package.member"
)

// value is what an expression stands for, as far as the source tells.
type value struct {
	kind   kind
	text   string // literal text, library name, or name of a declaration
	file   *file
	node   node
	env    env // bindings of the closure or constructor
	router *router
	// setting is the name of the setting that may replace a literal.
	setting string
	wrapped bool // an async function whose errors reach the error middleware
}

// env binds parameter names to the values of a call.
type env map[string]value

const maxDepth = 24

func unknown() value { return value{} }

func lib(name string) value { return value{kind: vLib, text: name} }

var schemaLibs = []string{"celebrate.Joi", "zod", "joi", "@hapi/joi", "zod/v4", "zod/v3"}

func isSchemaLib(name string) bool {
	pkg := name
	for _, l := range schemaLibs {
		if pkg == l || strings.HasPrefix(pkg, l+".") {
			return true
		}
	}
	return false
}

// eval reads an expression in the scope it is written in.
func (a *analysis) eval(f *file, n node, e env, depth int) value {
	if f == nil || n.IsZero() || depth > maxDepth {
		return unknown()
	}
	at := value{file: f, node: n, env: e}
	switch n.Kind() {
	case "string":
		at.kind, at.text = vString, literal(n)
	case "template_string":
		return a.template(f, n, e, depth)
	case "number":
		at.kind, at.text = vNumber, n.Text()
	case "true", "false":
		at.kind, at.text = vBool, n.Kind()
	case "identifier", "shorthand_property_identifier", "this":
		return a.lookup(f, n, n.Text(), e, depth+1)
	case "member_expression":
		return a.member(a.eval(f, n.Field("object"), e, depth+1), n.Field("property").Text(), depth+1)
	case "subscript_expression":
		index := a.eval(f, n.Field("index"), e, depth+1)
		if index.kind == vString || index.kind == vNumber {
			return a.member(a.eval(f, n.Field("object"), e, depth+1), index.text, depth+1)
		}
	case "call_expression":
		return a.call(f, n, e, depth+1)
	case "new_expression":
		class := a.eval(f, n.Field("constructor"), e, depth+1)
		switch class.kind {
		case vClass:
			return value{kind: vInstance, text: class.text, file: class.file, node: class.node, env: e}
		case vLib:
			return lib(class.text + "()")
		}
	case "object":
		at.kind = vObject
	case "array":
		at.kind = vArray
	case "arrow_function", "function_expression", "function", "function_declaration", "method_definition":
		at.kind, at.text = vFunc, n.Field("name").Text()
	case "class_declaration", "class", "abstract_class_declaration":
		at.kind, at.text = vClass, n.Field("name").Text()
	case "binary_expression":
		return a.binary(f, n, e, depth)
	case "parenthesized_expression", "as_expression", "non_null_expression", "satisfies_expression",
		"await_expression", "type_assertion":
		for _, c := range n.NamedChildren() {
			return a.eval(f, c, e, depth+1)
		}
	case "assignment_expression":
		return a.eval(f, n.Field("right"), e, depth+1)
	default:
		return unknown()
	}
	return at
}

func (a *analysis) template(f *file, n node, e env, depth int) value {
	out := value{kind: vString, file: f, node: n}
	text := n.Text()
	start, last := n.Range().StartByte, 1
	var b strings.Builder
	for _, c := range n.NamedChildren() {
		if c.Kind() != "template_substitution" {
			continue
		}
		parts := c.NamedChildren()
		if len(parts) != 1 {
			return unknown()
		}
		v := a.eval(f, parts[0], e, depth+1)
		if v.kind != vString && v.kind != vNumber {
			return value{setting: v.setting}
		}
		r := c.Range()
		b.WriteString(text[last : r.StartByte-start])
		b.WriteString(v.text)
		last = r.EndByte - start
		if v.setting != "" {
			out.setting = v.setting
		}
	}
	b.WriteString(text[last : len(text)-1])
	out.text = b.String()
	return out
}

func (a *analysis) binary(f *file, n node, e env, depth int) value {
	left := a.eval(f, n.Field("left"), e, depth+1)
	right := a.eval(f, n.Field("right"), e, depth+1)
	switch n.Field("operator").Text() {
	case "+":
		if left.kind == vString && right.kind == vString {
			left.text += right.text
			if left.setting == "" {
				left.setting = right.setting
			}
			return left
		}
	case "||", "??":
		if left.kind == vString || left.kind == vNumber {
			return left
		}
		if left.setting != "" { // a setting with a fallback
			right.setting = left.setting
			return right
		}
		return unknown()
	}
	setting := left.setting
	if setting == "" {
		setting = right.setting
	}
	return value{setting: setting}
}

// member reads a property of a value.
func (a *analysis) member(v value, name string, depth int) value {
	if depth > maxDepth {
		return unknown()
	}
	switch v.kind {
	case vFunc, vRouter:
		if name == "default" { // "require(x).default"
			return v
		}
		return value{kind: vUnknown, text: name}
	case vLib:
		if status, ok := statusByName(name); ok && strings.HasPrefix(v.text, "http-status") {
			return value{kind: vNumber, text: strconv.Itoa(status)}
		}
		if v.text == "process.env" {
			return value{setting: name}
		}
		return lib(v.text + "." + name)
	case vModule:
		return a.exported(v.file, name, depth+1)
	case vObject:
		return a.property(v, name, depth)
	case vInstance, vClass:
		return a.classMember(v, name, depth)
	case vSchema:
		return value{kind: vUnknown, text: name}
	}
	return value{setting: v.setting}
}

func (a *analysis) property(v value, name string, depth int) value {
	for _, c := range v.node.NamedChildren() {
		switch c.Kind() {
		case "pair":
			if strings.Trim(c.Field("key").Text(), "\"'") == name {
				return a.eval(v.file, c.Field("value"), v.env, depth+1)
			}
		case "shorthand_property_identifier":
			if c.Text() == name {
				return a.lookup(v.file, c, name, v.env, depth+1)
			}
		case "method_definition":
			if c.Field("name").Text() == name {
				return value{kind: vFunc, text: name, file: v.file, node: c, env: v.env}
			}
		case "spread_element":
			if parts := c.NamedChildren(); len(parts) == 1 {
				if from := a.eval(v.file, parts[0], v.env, depth+1); from.kind == vObject {
					if found := a.property(from, name, depth+1); found.kind != vUnknown {
						return found
					}
				}
			}
		}
	}
	return unknown()
}

// exported finds a name among what a module offers.
func (a *analysis) exported(f *file, name string, depth int) value {
	if f == nil || depth > maxDepth {
		return unknown()
	}
	if x, ok := f.exports[name]; ok {
		return a.exportValue(f, x, depth+1)
	}
	if x, ok := f.exports["default"]; ok {
		if d := a.exportValue(f, x, depth+1); d.kind == vObject || d.kind == vInstance {
			return a.member(d, name, depth+1)
		}
	}
	for _, spec := range f.stars {
		if v := a.exported(a.module(f, spec), name, depth+1); v.kind != vUnknown {
			return v
		}
	}
	return unknown()
}

func (a *analysis) exportValue(f *file, x export, depth int) value {
	if x.spec != "" {
		return a.imported(f, x.spec, x.name, depth+1)
	}
	v := a.eval(f, x.node, nil, depth+1)
	if v.kind == vFunc && v.text == "" {
		v.text = x.name
	}
	return v
}

// imported reads a name of another module; "default" is the module itself
// when it states none, and "*" is the namespace.
func (a *analysis) imported(f *file, spec, name string, depth int) value {
	target := a.module(f, spec)
	if target == nil {
		if strings.HasPrefix(spec, ".") {
			return unknown()
		}
		if name == "default" || name == "*" {
			return lib(spec)
		}
		return lib(spec + "." + name)
	}
	module := value{kind: vModule, file: target}
	switch name {
	case "*":
		return module
	case "default":
		if x, ok := target.exports["default"]; ok {
			return a.exportValue(target, x, depth+1)
		}
		return module
	}
	return a.exported(target, name, depth+1)
}

// number reads a literal status.
func (v value) number() (int, bool) {
	if v.kind != vNumber || v.setting != "" {
		return 0, false
	}
	n, err := strconv.Atoi(v.text)
	return n, err == nil
}

func (a *analysis) elements(v value, depth int) []value {
	if v.kind != vArray || depth > maxDepth {
		return []value{v}
	}
	var out []value
	for _, c := range v.node.NamedChildren() {
		switch {
		case c.Kind() == "comment":
		case c.Kind() == "spread_element":
			for _, p := range c.NamedChildren() {
				out = append(out, a.elements(a.eval(v.file, p, v.env, depth+1), depth+1)...)
			}
		default:
			out = append(out, a.elements(a.eval(v.file, c, v.env, depth+1), depth+1)...)
		}
	}
	return slices.Clip(out)
}
