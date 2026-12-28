package spring

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

const (
	typeEnum = "enum"
	typeVoid = "void"
	// maxTypeDepth bounds generic types that expand without end.
	maxTypeDepth = 8
)

// rtype is a resolved Java type.
type rtype struct {
	kind     string // a neutral scalar, array, map, ref, enum or void
	elem     *rtype
	class    *class // of a project ref or enum
	args     []*rtype
	external string // simple name of a library type
	raw      syntax.Node
	scope    *class // where an external type is written
}

var scalarTypes = map[string]string{
	"String": "string", "CharSequence": "string", "Character": "string", "char": "string",
	"URI": "string", "URL": "string", "LocalTime": "string", "OffsetTime": "string", "Duration": "string",
	"Period": "string", "Year": "string", "YearMonth": "string", "MonthDay": "string", "ZoneId": "string",
	"Currency": "string", "Locale": "string",
	"int": "integer", "Integer": "integer", "long": "integer", "Long": "integer", "short": "integer",
	"Short": "integer", "byte": "integer", "Byte": "integer", "BigInteger": "integer",
	"AtomicInteger": "integer", "AtomicLong": "integer",
	"double": "number", "Double": "number", "float": "number", "Float": "number", "BigDecimal": "number",
	"Number":  "number",
	"boolean": "boolean", "Boolean": "boolean", "AtomicBoolean": "boolean",
	"LocalDate": "date", "LocalDateTime": "datetime", "Instant": "datetime", "OffsetDateTime": "datetime",
	"ZonedDateTime": "datetime", "Date": "datetime", "Timestamp": "datetime",
	"UUID": "uuid", "MultipartFile": "binary", "FilePart": "binary", "Resource": "binary",
	"InputStreamResource": "binary", "ByteArrayResource": "binary", "StreamingResponseBody": "binary",
	"Object": "object", "JsonNode": "object", "ObjectNode": "object", "ArrayNode": "object",
}

var wrapperTypes = map[string]bool{
	"Mono": true, "ResponseEntity": true, "HttpEntity": true, "Optional": true, "CompletableFuture": true,
	"CompletionStage": true, "Future": true, "ListenableFuture": true, "DeferredResult": true,
	"Callable": true, "WebAsyncTask": true,
}

var arrayTypes = map[string]bool{
	"Flux": true, "List": true, "Set": true, "Collection": true, "Iterable": true, "Stream": true,
	"ArrayList": true, "LinkedList": true, "HashSet": true, "LinkedHashSet": true, "TreeSet": true,
	"SortedSet": true, "Queue": true, "Deque": true,
}

var mapTypes = map[string]bool{
	"Map": true, "HashMap": true, "LinkedHashMap": true, "TreeMap": true, "ConcurrentHashMap": true,
	"SortedMap": true, "MultiValueMap": true,
}

func scalar(kind string) *rtype { return &rtype{kind: kind} }

// typeOf resolves a type written inside a class. env binds type parameters.
func (a *analysis) typeOf(scope *class, n syntax.Node, env map[string]*rtype, depth int) *rtype {
	if n.IsZero() || depth > maxTypeDepth {
		return scalar("unknown")
	}
	switch n.Kind() {
	case "void_type":
		return scalar(typeVoid)
	case "integral_type", "floating_point_type", "boolean_type":
		return a.named(scope, n, n.Text(), nil, env, depth)
	case "array_type":
		parts := n.NamedChildren()
		if len(parts) == 0 {
			return scalar("unknown")
		}
		t, dimensions := a.typeOf(scope, parts[0], env, depth+1), strings.Count(n.Field("dimensions").Text(), "[")
		if parts[0].Text() == "byte" {
			t, dimensions = scalar("binary"), dimensions-1
		}
		for range min(dimensions, maxTypeDepth) {
			t = &rtype{kind: knowledge.TypeArray, elem: t}
		}
		return t
	case "annotated_type", "wildcard":
		parts := n.NamedChildren()
		if len(parts) == 0 || strings.Contains(n.Text(), " super ") {
			return scalar("unknown")
		}
		return a.typeOf(scope, parts[len(parts)-1], env, depth+1)
	case "generic_type":
		base := n.NamedChildren()[0]
		var args []syntax.Node
		for _, c := range child(n, "type_arguments").NamedChildren() {
			if !strings.HasSuffix(c.Kind(), "comment") {
				args = append(args, c)
			}
		}
		return a.named(scope, base, base.Text(), args, env, depth)
	default:
		return a.named(scope, n, n.Text(), nil, env, depth)
	}
}

func (a *analysis) named(scope *class, n syntax.Node, name string, argNodes []syntax.Node, env map[string]*rtype, depth int) *rtype {
	if t := env[name]; t != nil {
		return t
	}
	var args []*rtype
	for _, c := range argNodes {
		args = append(args, a.typeOf(scope, c, env, depth+1))
	}
	if c := a.resolve(scope.file, name); c != nil {
		if c.kind == reader.KindEnum {
			return &rtype{kind: typeEnum, class: c}
		}
		return &rtype{kind: knowledge.TypeRef, class: c, args: args}
	}
	short := simpleName(name)
	switch {
	case short == "Void":
		return scalar(typeVoid)
	case scalarTypes[short] != "":
		return scalar(scalarTypes[short])
	case wrapperTypes[short]:
		if len(args) == 0 {
			return scalar("unknown")
		}
		return args[0]
	case arrayTypes[short]:
		elem := scalar("unknown")
		if len(args) > 0 {
			elem = args[0]
		}
		return &rtype{kind: knowledge.TypeArray, elem: elem}
	case mapTypes[short]:
		elem := scalar("unknown")
		if len(args) == 2 {
			elem = args[1]
		}
		return &rtype{kind: knowledge.TypeMap, elem: elem}
	}
	for s := scope; s != nil; s = a.classes[s.qualified[:max(0, strings.LastIndex(s.qualified, "."))]] {
		for _, p := range s.params {
			if p == name {
				return scalar("unknown")
			}
		}
	}
	return &rtype{kind: knowledge.TypeRef, external: short, args: args, raw: n, scope: scope}
}

// neutral returns the neutral type name.
func (a *analysis) neutral(t *rtype) string {
	switch t.kind {
	case knowledge.TypeArray, knowledge.TypeMap:
		return t.kind + "<" + a.neutral(t.elem) + ">"
	case knowledge.TypeRef:
		return knowledge.TypeRef + ":" + a.schemaName(t)
	case typeEnum:
		return "string"
	case typeVoid:
		return "unknown"
	default:
		return t.kind
	}
}

// schemaName names a project or library type, with its type arguments.
func (a *analysis) schemaName(t *rtype) string {
	name := t.external
	if t.class != nil {
		name = a.typeName(t.class)
	}
	if len(t.args) == 0 || t.class == nil {
		return name
	}
	args := make([]string, len(t.args))
	for i, arg := range t.args {
		args[i] = a.argumentName(arg)
	}
	return name + "<" + strings.Join(args, ",") + ">"
}

// argumentName names a type inside the name of a schema, where references are
// written by their schema name alone.
func (a *analysis) argumentName(t *rtype) string {
	switch t.kind {
	case knowledge.TypeArray, knowledge.TypeMap:
		return t.kind + "<" + a.argumentName(t.elem) + ">"
	case knowledge.TypeRef, typeEnum:
		return a.schemaName(t)
	default:
		return a.neutral(t)
	}
}

// schemaOf is the schema name of a reference, "" otherwise.
func (a *analysis) schemaOf(t *rtype) string {
	if t.kind == knowledge.TypeRef {
		return a.schemaName(t)
	}
	return ""
}

// externalGap reports a type whose content is not in the project.
func (a *analysis) externalGap(t *rtype, operation string) {
	reason, message := a.missing(a.importOf(t.scope.file, t.external))
	a.gap(reason, t.external, message, operation, a.ref(t.scope.file, t.raw, t.external))
}
