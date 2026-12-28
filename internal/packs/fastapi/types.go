package fastapi

import (
	"context"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// typeKind is how FastAPI treats a type.
type typeKind int

const (
	kindScalar   typeKind = iota // read from the path or the query
	kindSeq                      // list or set
	kindMap                      // dict
	kindModel                    // a model of the project
	kindFile                     // an upload
	kindSpecial                  // filled by the framework, such as Request
	kindPlain                    // a class of the project that is not a model
	kindExternal                 // a type of a library
)

// typeInfo is what an annotation says.
type typeInfo struct {
	typ      string // neutral type
	display  string // used in generic schema names
	kind     typeKind
	nullable bool
	rules    []rule     // constraints carried by the type
	meta     []metadata // other Annotated metadata, such as Query or Depends
	external string     // name of the unknown library type
	plain    *def       // class of the project that is not a model
}

// metadata is one Annotated argument with the scope it is read in.
type metadata struct {
	e expr
	s *scope
}

// bindings are the type arguments of a generic class.
type bindings map[string]typeInfo

func scalar(typ string) typeInfo { return typeInfo{typ: typ, display: typ, kind: kindScalar} }

// libraryTypes are the types of the standard library, Pydantic and FastAPI.
var libraryTypes = map[string]string{
	"str": "string", "int": "integer", "float": "number", "bool": "boolean", "bytes": "binary",
	"datetime": "datetime", "date": "date", "time": "string", "timedelta": "string",
	"UUID": "uuid", "UUID1": "uuid", "UUID3": "uuid", "UUID4": "uuid", "UUID5": "uuid",
	"Decimal": "number", "Any": "unknown", "object": "object", "Path": "string",
	"EmailStr": "string", "NameEmail": "string", "SecretStr": "string", "SecretBytes": "binary",
	"HttpUrl": "string", "AnyUrl": "string", "AnyHttpUrl": "string", "UrlConstraints": "string",
	"PostgresDsn": "string", "RedisDsn": "string", "IPvAnyAddress": "string", "IPv4Address": "string",
	"IPv6Address": "string", "FilePath": "string", "DirectoryPath": "string", "Json": "object",
	"StrictStr": "string", "StrictInt": "integer", "StrictFloat": "number", "StrictBool": "boolean",
	"PositiveInt": "integer", "NegativeInt": "integer", "NonNegativeInt": "integer", "NonPositiveInt": "integer",
	"PositiveFloat": "number", "NegativeFloat": "number", "NonNegativeFloat": "number",
	"FutureDate": "date", "PastDate": "date", "AwareDatetime": "datetime", "NaiveDatetime": "datetime",
	"FutureDatetime": "datetime", "PastDatetime": "datetime",
}

var impliedRules = map[string]string{
	"EmailStr": "email", "PositiveInt": "positive", "PositiveFloat": "positive",
	"NegativeInt": "negative", "NegativeFloat": "negative",
	"NonNegativeInt": "positive_or_zero", "NonNegativeFloat": "positive_or_zero",
	"NonPositiveInt": "negative_or_zero",
}

var (
	typePackages = []string{"builtins", "typing", "typing_extensions", "datetime", "uuid", "decimal",
		"pathlib", "ipaddress", "pydantic", "pydantic_extra_types", "collections", "fastapi", "starlette"}
	sequences = []string{"list", "List", "set", "Set", "frozenset", "FrozenSet", "Sequence",
		"MutableSequence", "Iterable", "tuple", "Tuple", "deque", "Deque"}
	mappings = []string{"dict", "Dict", "Mapping", "MutableMapping", "OrderedDict", "DefaultDict"}
	specials = []string{"Request", "Response", "WebSocket", "BackgroundTasks", "HTTPConnection", "SecurityScopes"}
)

// typeOf maps an annotation to a neutral type.
func (c *code) typeOf(s *scope, e expr, bound bindings, depth int) typeInfo {
	if depth > maxDepth || e.zero() {
		return scalar("unknown")
	}
	switch e.kind {
	case exprNone:
		t := scalar("unknown")
		t.nullable = true
		return t
	case exprString:
		if inner, ok := c.parse(e); ok {
			return c.typeOf(s, inner, bound, depth+1)
		}
	case exprUnion:
		return c.union(s, e.args, bound, depth)
	case exprSubscript:
		return c.generic(s, e, bound, depth)
	case exprCall:
		return c.constrained(s, e, bound, depth)
	case exprName:
		return c.named(s, e.text, bound, depth)
	}
	return scalar("unknown")
}

// parse reads a forward reference written as a string. The node of the result
// stays the string, so that lines are those of the source.
func (c *code) parse(e expr) (expr, bool) {
	tree, ok := c.strings[e.text]
	if !ok {
		var err error
		tree, err = syntax.Parse(context.Background(), syntax.Python, []byte(e.text))
		if err != nil {
			return expr{}, false
		}
		c.strings[e.text] = tree
	}
	children := tree.Root().NamedChildren()
	if tree.HasErrors() || len(children) != 1 {
		return expr{}, false
	}
	n := children[0]
	if n.Kind() == "expression_statement" && len(n.NamedChildren()) == 1 {
		n = n.NamedChildren()[0]
	}
	return relocate(convert(n), e.node), true
}

func relocate(e expr, node syntax.Node) expr {
	e.node = node
	if e.base != nil {
		base := relocate(*e.base, node)
		e.base = &base
	}
	for i := range e.args {
		e.args[i] = relocate(e.args[i], node)
	}
	return e
}

func (c *code) union(s *scope, members []expr, bound bindings, depth int) typeInfo {
	var found []typeInfo
	nullable := false
	for _, m := range members {
		if m.kind == exprNone {
			nullable = true
			continue
		}
		found = append(found, c.typeOf(s, m, bound, depth+1))
	}
	out := scalar("unknown")
	switch {
	case len(found) == 1:
		out = found[0]
	case slices.ContainsFunc(found, func(t typeInfo) bool { return t.kind != kindScalar }):
		out.typ, out.display, out.kind = "object", "object", kindMap
	}
	out.nullable = out.nullable || nullable
	return out
}

// generic reads "base[args]".
func (c *code) generic(s *scope, e expr, bound bindings, depth int) typeInfo {
	if e.base.kind != exprName || len(e.args) == 0 {
		return scalar("unknown")
	}
	d, ok := c.denote(s, e.base.text)
	if !ok {
		return scalar("unknown")
	}
	name := libraryName(d, typePackages...)
	switch {
	case name == "Annotated":
		t := c.typeOf(s, e.args[0], bound, depth+1)
		t.rules, t.meta = slices.Clip(t.rules), slices.Clip(t.meta)
		for _, m := range e.args[1:] {
			if rules, ok := c.metadataRules(s, m); ok {
				t.rules = append(t.rules, rules...)
			} else {
				t.meta = append(t.meta, metadata{m, s})
			}
		}
		return t
	case name == "Optional":
		t := c.typeOf(s, e.args[0], bound, depth+1)
		t.nullable = true
		return t
	case name == "Union":
		return c.union(s, e.args, bound, depth)
	case name == "Literal":
		return c.literal(s, e)
	case name == "Required" || name == "NotRequired" || name == "Final" || name == "Json":
		return c.typeOf(s, e.args[0], bound, depth+1)
	case slices.Contains(sequences, name):
		return arrayOf(c.typeOf(s, e.args[0], bound, depth+1))
	case slices.Contains(mappings, name) && len(e.args) == 2:
		v := c.typeOf(s, e.args[1], bound, depth+1)
		return typeInfo{typ: "map<" + v.typ + ">", display: "map<" + v.display + ">", kind: kindMap}
	case d.kind == defClass && c.isModel(d):
		var args []typeInfo
		for _, a := range e.args {
			args = append(args, c.typeOf(s, a, bound, depth+1))
		}
		return c.model(d, args)
	}
	return c.named(s, e.base.text, bound, depth)
}

func arrayOf(elem typeInfo) typeInfo {
	return typeInfo{typ: "array<" + elem.typ + ">", display: "list<" + elem.display + ">",
		kind: kindSeq, external: elem.external}
}

func (c *code) named(s *scope, name string, bound bindings, depth int) typeInfo {
	if t, ok := bound[name]; ok {
		return t
	}
	d, ok := c.denote(s, name)
	if !ok {
		return typeInfo{typ: "unknown", display: last(name), kind: kindExternal, external: name}
	}
	switch d.kind {
	case defLibrary:
		return c.libraryType(d)
	case defClass:
		if values, typ, ok := c.enum(d); ok {
			t := scalar(typ)
			t.display = d.name
			at := []site{{d.file, d.node.Field("name")}}
			t.rules = []rule{{name: "enum", enum: values, at: at, derived: true}}
			return t
		}
		if c.isModel(d) {
			return c.model(d, nil)
		}
		return typeInfo{typ: "object", display: d.name, kind: kindPlain, plain: d}
	case defVariable:
		return c.alias(d, bound, depth)
	}
	return scalar("unknown")
}

// alias follows "Name = <type>".
func (c *code) alias(d *def, bound bindings, depth int) typeInfo {
	value := d.value()
	if value.kind == exprCall && value.base.kind == exprName {
		switch last(value.base.text) {
		case "TypeVar":
			return scalar("unknown")
		case "NewType":
			if len(value.args) == 2 {
				return c.typeOf(d.scope, value.args[1], bound, depth+1)
			}
		}
	}
	return c.typeOf(d.scope, value, bound, depth+1)
}

func (c *code) libraryType(d *def) typeInfo {
	name := last(d.name)
	if libraryName(d, typePackages...) != "" {
		switch {
		case slices.Contains(specials, name):
			return typeInfo{typ: "object", display: name, kind: kindSpecial}
		case name == "UploadFile":
			return typeInfo{typ: "binary", display: "binary", kind: kindFile}
		case slices.Contains(sequences, name):
			return arrayOf(scalar("unknown"))
		case slices.Contains(mappings, name):
			return typeInfo{typ: "map<unknown>", display: "map", kind: kindMap}
		}
		if typ, ok := libraryTypes[name]; ok {
			t := scalar(typ)
			if implied, ok := impliedRules[name]; ok {
				t.rules = []rule{{name: implied}}
			}
			return t
		}
	}
	return typeInfo{typ: "unknown", display: name, kind: kindExternal, external: name}
}
