package express

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

var implicitHeaders = []string{"authorization", "cookie", "content-type", "content-length", "host", "user-agent", "accept"}

// params emits the body, query and header parameters of an operation.
func (r *run) params() {
	a, id := r.a, r.op.id
	validated := map[string]map[string]bool{}
	for _, v := range r.validations {
		if v.part == "params" {
			continue
		}
		names := validated[v.part]
		if names == nil {
			names = map[string]bool{}
			validated[v.part] = names
		}
		if v.part == "body" {
			a.emitSchema(v.schema, 0)
			value := knowledge.Value{Location: "body", Name: "body", Type: v.schema.neutral(), Schema: v.schema.ref(), Required: yesValue()}
			a.fact(knowledge.KindParameter, id, "body", value, chain(v.cited))
			continue
		}
		for _, field := range v.schema.fields {
			names[field.name] = true
			r.field(v, field)
		}
	}
	for _, in := range r.reads {
		switch {
		case in.part == "body":
			r.body(in, validated["body"] != nil)
		case in.name == "":
		case in.name == "*" && validated[in.part] != nil:
		case in.name == "*":
			a.unsupported(in.symbol, "A field whose name is computed is read.", id, in.ref)
		case validated[in.part][in.name]:
		case in.part == "query":
			value := knowledge.Value{Location: "query", Name: in.name, Type: "string", Required: noValue()}
			a.fact(knowledge.KindParameter, id, "query."+in.name, value, chain(in.ref))
		case !slices.Contains(implicitHeaders, strings.ToLower(in.name)):
			value := knowledge.Value{Location: "header", Name: in.name, Type: "string", Required: noValue()}
			a.fact(knowledge.KindParameter, id, "header."+in.name, value, chain(in.ref))
		}
	}
}

// body records the fields read from a body that no schema describes.
func (r *run) body(in read, validated bool) {
	if validated {
		return
	}
	a, id := r.a, r.op.id
	value := knowledge.Value{Location: "body", Name: "body", Type: "object"}
	a.fact(knowledge.KindParameter, id, "body", value, chain(in.ref))
	a.unsupported(in.symbol, "The body has no schema; the fields that are read need review.", id, in.ref)
	if in.name != "" && in.name != "*" {
		a.propose(knowledge.KindSchemaField, id, "body."+in.name, knowledge.Value{Name: in.name, Type: "unknown"})
	}
}

// field emits a query or header parameter described by a schema.
func (r *run) field(v validation, f field) {
	a, id := r.a, r.op.id
	location := v.part
	if location == "headers" {
		location = "header"
	}
	s := f.schema
	required := !s.optional
	value := knowledge.Value{Location: location, Name: f.name, Type: s.neutral(), Enum: s.enum, Required: &required}
	subject := location + "." + f.name
	a.fact(knowledge.KindParameter, id, subject, value, chain(f.at, f.from))
	for _, c := range s.constraints {
		a.fact(knowledge.KindConstraint, id, subject, c.value(), chain(f.at, c.from, f.from))
	}
}

func yesValue() *bool { b := true; return &b }

func noValue() *bool { b := false; return &b }
