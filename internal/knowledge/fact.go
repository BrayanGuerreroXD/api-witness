// Package knowledge holds the neutral model of what ApiWitness knows about an
// API: facts, the evidence that supports them, and the gaps that remain. It
// depends only on the standard library.
package knowledge

import (
	"slices"
	"strings"
	"time"
)

// FactKind says what a fact is about.
type FactKind string

// The fact kinds.
const (
	KindOperation      FactKind = "operation"
	KindParameter      FactKind = "parameter"
	KindSchemaField    FactKind = "schema_field"
	KindConstraint     FactKind = "constraint"
	KindOutcome        FactKind = "outcome"
	KindResponseSchema FactKind = "response_schema"
	KindCall           FactKind = "call"
	KindAuth           FactKind = "auth"
)

// Kinds returns every fact kind.
func Kinds() []FactKind {
	return []FactKind{
		KindOperation, KindParameter, KindSchemaField, KindConstraint,
		KindOutcome, KindResponseSchema, KindCall, KindAuth,
	}
}

// Valid reports whether k is a known kind.
func (k FactKind) Valid() bool { return slices.Contains(Kinds(), k) }

// Condition is the circumstance under which an operation behaves in a way.
type Condition string

// The fixed conditions. Exception conditions are built with ExceptionCondition.
const (
	ConditionSuccess         Condition = "success"
	ConditionInvalidInput    Condition = "invalid_input"
	ConditionUnauthenticated Condition = "unauthenticated"
	ConditionForbidden       Condition = "forbidden"
	ConditionNotFound        Condition = "not_found"
	ConditionConflict        Condition = "conflict"
)

const exceptionPrefix = "exception:"

// ExceptionCondition returns the condition "exception:<symbol>".
func ExceptionCondition(symbol string) Condition {
	return Condition(exceptionPrefix + symbol)
}

// ExceptionSymbol returns the symbol of an exception condition.
func (c Condition) ExceptionSymbol() (string, bool) {
	symbol, ok := strings.CutPrefix(string(c), exceptionPrefix)
	return symbol, ok && symbol != ""
}

// Valid reports whether c belongs to the closed set of conditions.
func (c Condition) Valid() bool {
	switch c {
	case ConditionSuccess, ConditionInvalidInput, ConditionUnauthenticated,
		ConditionForbidden, ConditionNotFound, ConditionConflict:
		return true
	}
	_, ok := c.ExceptionSymbol()
	return ok
}

// Value is the content of a fact. It is flat and neutral: each kind uses the
// fields it needs and the others are omitted.
type Value struct {
	Method    string            `json:"method,omitempty"`
	Path      string            `json:"path,omitempty"`
	Location  string            `json:"location,omitempty"` // path, query, header or body
	Name      string            `json:"name,omitempty"`
	Type      string            `json:"type,omitempty"` // a neutral type, see ParseType
	Rule      string            `json:"rule,omitempty"` // constraint name, such as not_blank or enum
	Args      map[string]string `json:"args,omitempty"`
	Enum      []string          `json:"enum,omitempty"`
	Required  *bool             `json:"required,omitempty"`
	Nullable  *bool             `json:"nullable,omitempty"`
	Condition Condition         `json:"condition,omitempty"`
	Status    int               `json:"status,omitempty"`
	Schema    string            `json:"schema,omitempty"`
	From      string            `json:"from,omitempty"`
	To        string            `json:"to,omitempty"`
	Scheme    string            `json:"scheme,omitempty"`
}

// ObservationResult says whether a run agreed with a fact.
type ObservationResult string

// The observation results. A fact with no Observation is unobserved.
const (
	ResultConfirmed    ObservationResult = "confirmed"
	ResultContradicted ObservationResult = "contradicted"
)

// Observation is what one run showed about a fact. It applies only to its
// environment and date.
type Observation struct {
	Result         ObservationResult `json:"result"`
	RunID          string            `json:"run_id"`
	StepID         string            `json:"step_id"`
	Environment    string            `json:"environment"`
	At             time.Time         `json:"at"`
	ObservedStatus int               `json:"observed_status,omitempty"`
}

// Fact is a typed statement about an API. Its origin is not stored: it is
// computed from Evidence by Fact.Origin.
type Fact struct {
	ID          string       `json:"id"`
	Kind        FactKind     `json:"kind"`
	Operation   string       `json:"operation,omitempty"` // see OperationID; empty for schema-level facts
	Subject     string       `json:"subject,omitempty"`
	Value       Value        `json:"value"`
	Evidence    []Evidence   `json:"evidence,omitempty"`
	ProposedBy  string       `json:"proposed_by,omitempty"`
	Observation *Observation `json:"observation,omitempty"`
	Stale       bool         `json:"stale,omitempty"`
	Conflicts   []string     `json:"conflicts,omitempty"` // ids of facts that disagree
}
