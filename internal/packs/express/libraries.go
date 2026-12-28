package express

import (
	"slices"
	"strings"
)

var requestParts = []string{"body", "query", "params", "headers"}

// parts turns an object such as { body: schema, query: schema } into the
// validations it describes.
func (a *analysis) parts(v value) []validation {
	var out []validation
	if v.kind != vObject {
		return nil
	}
	for _, part := range requestParts {
		if s := a.member(v, part, 0); s.kind == vSchema {
			schema := a.schemaOf(s, 0)
			name := schema.name
			if name == "" {
				name = a.keyName(v, part)
			}
			out = append(out, validation{schema: schema.named(name), part: part})
		}
	}
	return out
}

// keyName names an inline schema after the declaration that holds it, such as
// "register.body".
func (a *analysis) keyName(object value, part string) string {
	switch p := object.node.Parent(); p.Kind() {
	case "variable_declarator":
		return p.Field("name").Text() + "." + part
	case "pair":
		return strings.Trim(p.Field("key").Text(), "\"'") + "." + part
	}
	return ""
}

// celebrate reads the schemas given to the celebrate middleware. It reports
// whether the step is one.
func (r *run) celebrate(s step) bool {
	call := s.fn.node
	if !strings.HasPrefix(s.fn.text, "celebrate") || call.Kind() != "call_expression" {
		return false
	}
	args := arguments(call)
	if len(args) == 0 {
		return false
	}
	found := r.a.parts(r.a.eval(s.fn.file, args[0], nil, 0))
	if len(found) == 0 {
		return false
	}
	ref := r.a.line(s.fn.file, call, "")
	for _, v := range found {
		v.cited = s.applied
		v.schema = v.schema.named(sanitize(r.op.id))
		r.validations = append(r.validations, v)
	}
	err := thrown{name: "CelebrateError", classes: []string{"CelebrateError", "Error"}, schema: true, known: true,
		forwarded: true, ref: ref, statusRef: ref}
	// The errors() middleware of the library answers 400.
	if r.celebrateErrors() {
		err.status = 400
	}
	r.thrown = append(r.thrown, err)
	return true
}

// celebrateErrors reports whether the application installs errors() of
// celebrate.
func (r *run) celebrateErrors() bool {
	if r.a.answers != nil {
		return *r.a.answers
	}
	found := slices.ContainsFunc(r.a.ordered, func(app *router) bool {
		return slices.ContainsFunc(app.regs, func(reg registration) bool {
			return reg.method == "use" && slices.ContainsFunc(reg.handlers, func(n node) bool {
				v := r.a.eval(reg.file, n, reg.env, 0)
				return v.kind == vLib && strings.HasPrefix(v.text, "celebrate.errors")
			})
		})
	})
	r.a.answers = &found
	return found
}

// compiled finds the object handed to "Joi.compile" below a chain such as
// "Joi.compile(x).prefs(...)".
func (w *walker) compiled(f frame, n node) []validation {
	for n.Kind() == "call_expression" {
		fn := n.Field("function")
		if fn.Kind() != "member_expression" {
			break
		}
		args := arguments(n)
		if fn.Field("property").Text() == "compile" && len(args) == 1 {
			if object := w.r.a.eval(f.f, fn.Field("object"), f.env, 0); object.kind == vLib && isSchemaLib(object.text) {
				return w.r.a.parts(w.picked(f, args[0]))
			}
		}
		n = fn.Field("object")
	}
	if n.Kind() == "identifier" { // const compiled = Joi.compile(x)
		if v := w.r.a.eval(f.f, n, f.env, 0); v.kind == vUnknown {
			if d := declaratorOf(n); !d.IsZero() {
				return w.compiled(f, d)
			}
		}
	}
	return nil
}

// picked reads an object, looking through a helper that keeps some of its
// keys, such as pick(schema, ["body"]).
func (w *walker) picked(f frame, n node) value {
	v := w.r.a.eval(f.f, n, f.env, 0)
	if v.kind == vObject {
		return v
	}
	if d := declaratorOf(n); !d.IsZero() {
		n = d
	}
	if n.Kind() == "call_expression" {
		if args := arguments(n); len(args) == 2 {
			return w.r.a.eval(f.f, args[0], f.env, 0)
		}
	}
	return v
}

// declaratorOf returns the value of the declaration of an identifier in the
// blocks around it.
func declaratorOf(n node) node {
	if n.Kind() != "identifier" {
		return node{}
	}
	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		if p.Kind() != "statement_block" {
			continue
		}
		for _, s := range p.NamedChildren() {
			for _, d := range s.NamedChildren() {
				if d.Kind() == "variable_declarator" && d.Field("name").Text() == n.Text() {
					return d.Field("value")
				}
			}
		}
	}
	return node{}
}
