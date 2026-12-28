package scenario

import (
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// FactSource is what validation needs to know about an API.
type FactSource interface {
	// Fact returns the fact with that id.
	Fact(id string) (knowledge.Fact, bool)
	// OperationFacts returns the facts about one operation, such as
	// "POST /api/users", in a stable order.
	OperationFacts(operation string) []knowledge.Fact
	// SchemaFacts returns the schema_field and constraint facts whose subject
	// is a field of the named schema, as in "User.email".
	SchemaFacts(schema string) []knowledge.Fact
}

type factList struct {
	byID        map[string]knowledge.Fact
	byOperation map[string][]knowledge.Fact
	bySchema    map[string][]knowledge.Fact
}

// NewFacts indexes a list of facts as a FactSource.
func NewFacts(facts []knowledge.Fact) FactSource {
	l := &factList{
		byID:        map[string]knowledge.Fact{},
		byOperation: map[string][]knowledge.Fact{},
		bySchema:    map[string][]knowledge.Fact{},
	}
	for _, f := range facts {
		l.byID[f.ID] = f
		operation := f.Operation
		if operation == "" && f.Kind == knowledge.KindOperation {
			operation = knowledge.OperationID(f.Value.Method, f.Value.Path)
		}
		if operation != "" {
			l.byOperation[operation] = append(l.byOperation[operation], f)
			continue
		}
		if f.Kind == knowledge.KindSchemaField || f.Kind == knowledge.KindConstraint {
			if dot := strings.LastIndex(f.Subject, "."); dot > 0 {
				l.bySchema[f.Subject[:dot]] = append(l.bySchema[f.Subject[:dot]], f)
			}
		}
	}
	return l
}

func (l *factList) Fact(id string) (knowledge.Fact, bool) {
	f, ok := l.byID[id]
	return f, ok
}

func (l *factList) OperationFacts(operation string) []knowledge.Fact {
	return l.byOperation[operation]
}

func (l *factList) SchemaFacts(schema string) []knowledge.Fact { return l.bySchema[schema] }

// fieldName is the last part of a subject such as "User.email".
func fieldName(f knowledge.Fact) string {
	return f.Subject[strings.LastIndex(f.Subject, ".")+1:]
}

// schemaName returns the schema a type refers to, through arrays and maps.
func schemaName(typ string) string {
	t, err := knowledge.ParseType(typ)
	if err != nil {
		return ""
	}
	for t.Elem != nil {
		t = *t.Elem
	}
	return t.Ref
}

// valueType is the neutral type of a body described by a fact: its type, or a
// reference to its schema.
func valueType(v knowledge.Value) string {
	switch {
	case v.Type != "":
		return v.Type
	case v.Schema == "":
		return ""
	case knowledge.ValidType(v.Schema):
		return v.Schema
	default:
		return knowledge.TypeRef + ":" + v.Schema
	}
}

// shape is what the facts say about one place in a body.
type shape struct {
	typ   string          // neutral type, empty when unknown
	field *knowledge.Fact // the schema_field fact that declares it
}

// walk follows path from a body of the given type. It reports whether the path
// exists, and whether the facts know enough to tell.
func walk(facts FactSource, typ string, path []Segment) (at shape, found, known bool) {
	at.typ = typ
	for _, segment := range path {
		t, err := knowledge.ParseType(at.typ)
		if err != nil {
			return shape{}, false, false
		}
		switch {
		case segment.IsIndex && t.Kind == knowledge.TypeArray:
			at = shape{typ: t.Elem.String()}
		case !segment.IsIndex && t.Kind == knowledge.TypeMap:
			at = shape{typ: t.Elem.String()}
		case !segment.IsIndex && t.Kind == knowledge.TypeRef:
			next, fields := field(facts, t.Ref, segment.Name)
			if next == nil {
				return shape{}, false, fields
			}
			at = shape{typ: valueType(next.Value), field: next}
		case t.Kind == "object" || t.Kind == "unknown":
			return shape{}, false, false
		default:
			return shape{}, false, true
		}
	}
	return at, true, true
}

// field returns the fact of a schema's field, and whether the schema has any
// field facts at all.
func field(facts FactSource, schema, name string) (*knowledge.Fact, bool) {
	known := false
	for _, f := range facts.SchemaFacts(schema) {
		if f.Kind != knowledge.KindSchemaField {
			continue
		}
		known = true
		if fieldName(f) == name {
			return &f, true
		}
	}
	return nil, known
}
