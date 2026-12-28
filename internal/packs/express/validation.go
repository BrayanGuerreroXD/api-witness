package express

import (
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// validation is a schema applied to a part of the request.
type validation struct {
	schema *schema
	part   string // body, query, params or headers
	cited  knowledge.SourceRef
}

var throwing = []string{"parse", "parseAsync", "validateAsync", "assert", "attempt"}

var checking = []string{"safeParse", "safeParseAsync", "validate"}

// schemaCall reads a call that validates request data.
func (w *walker) schemaCall(f frame, n node) bool {
	a := w.r.a
	fn, args := n.Field("function"), arguments(n)
	method := fn.Field("property").Text()
	throws := slices.Contains(throwing, method)
	if !throws && !slices.Contains(checking, method) || len(args) == 0 {
		return false
	}
	if found := w.compiled(f, fn.Field("object")); len(found) > 0 {
		for _, v := range found {
			v.cited = w.cite(f, n)
			w.r.validations = append(w.r.validations, v)
		}
		w.validated = true
		return true
	}
	object, data := a.eval(f.f, fn.Field("object"), f.env, 0), args[0]
	if object.kind == vLib && isSchemaLib(object.text) && len(args) > 1 { // Joi.assert(data, schema)
		object = a.eval(f.f, args[1], f.env, 0)
	}
	if object.kind != vSchema {
		return false
	}
	s := a.schemaOf(object, 0)
	if s.name == "" {
		s = s.named(sanitize(w.r.op.id))
	} else {
		s = s.named(s.name)
	}
	cited := w.cite(f, n)
	var parts []validation
	switch {
	case strings.HasPrefix(w.path(f, data), "req."):
		part := strings.Split(w.path(f, data), ".")[1]
		parts = append(parts, validation{s, part, cited})
	case data.Kind() == "object": // schema.parse({ body: req.body, ... })
		for _, p := range data.NamedChildren() {
			if path := w.path(f, p.Field("value")); strings.HasPrefix(path, "req.") {
				part := strings.Split(path, ".")[1]
				for _, field := range s.fields {
					if field.name == p.Field("key").Text() {
						parts = append(parts, validation{field.schema, part, cited})
					}
				}
			}
		}
	}
	if len(parts) == 0 {
		return false
	}
	w.r.validations = append(w.r.validations, parts...)
	w.validated = w.validated || !throws
	if throws {
		name := "ZodError"
		if s.joi {
			name = "ValidationError"
		}
		ref := a.line(f.f, n, f.symbol)
		*f.sink = append(*f.sink, thrown{name: name, classes: []string{name, "Error"}, schema: true, known: true, ref: ref, statusRef: ref})
	}
	return true
}

// cite is where a validated part is stated: the call in a handler, else the
// line that applies the middleware.
func (w *walker) cite(f frame, n node) knowledge.SourceRef {
	if w.final {
		return w.r.a.line(f.f, n, f.symbol)
	}
	return w.s.applied
}

// sanitize makes a schema name from an operation.
func sanitize(operation string) string {
	clean := strings.FieldsFunc(operation, func(r rune) bool { return strings.ContainsRune(" /{}:", r) })
	return strings.ToLower(strings.Join(clean, "_")) + "_body"
}
