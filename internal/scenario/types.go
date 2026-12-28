// Package scenario defines scenario files: ordered requests, extractions and
// assertions that a person can read, review and version.
package scenario

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// SchemaV1 is the value of the schema key of a version 1 scenario.
const SchemaV1 = "apiwitness.scenario/v1"

// Scenario is one scenario file. It holds no labels: they are computed on load.
type Scenario struct {
	Schema    string         `yaml:"schema" json:"schema"`
	ID        string         `yaml:"id" json:"id"`
	Name      string         `yaml:"name" json:"name"`
	Purpose   string         `yaml:"purpose,omitempty" json:"purpose,omitempty"`
	CreatedBy string         `yaml:"created_by,omitempty" json:"created_by,omitempty"`
	Vars      map[string]any `yaml:"vars,omitempty" json:"vars,omitempty"`
	Steps     []Step         `yaml:"steps" json:"steps"`
}

// Step is one request with what to take from and expect of its response.
type Step struct {
	ID        string              `yaml:"id" json:"id"`
	Operation string              `yaml:"operation" json:"operation"`
	Condition knowledge.Condition `yaml:"condition,omitempty" json:"condition,omitempty"`
	Always    bool                `yaml:"always,omitempty" json:"always,omitempty"`
	Request   Request             `yaml:"request,omitempty" json:"request,omitzero"`
	Extract   map[string]string   `yaml:"extract,omitempty" json:"extract,omitempty"` // variable to source, such as body.id
	Assert    []Assertion         `yaml:"assert,omitempty" json:"assert,omitempty"`
}

// Request is what a step sends.
type Request struct {
	Path    map[string]any    `yaml:"path,omitempty" json:"path,omitempty"`
	Query   map[string]any    `yaml:"query,omitempty" json:"query,omitempty"`
	Headers map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	Body    any               `yaml:"body,omitempty" json:"body,omitempty"`
}

// Assertion is one expectation. Its subject is Status, Body, Header or MaxMS.
//
// HasEquals tells "equals: null" apart from no equals. JSON keeps it through
// the methods below; a YAML decoder or encoder must handle it itself.
type Assertion struct {
	Status    *int   `yaml:"status,omitempty" json:"status,omitempty"`
	Body      string `yaml:"body,omitempty" json:"body,omitempty"` // path in the response body
	Exists    *bool  `yaml:"exists,omitempty" json:"exists,omitempty"`
	Type      string `yaml:"type,omitempty" json:"type,omitempty"` // a neutral type
	In        []any  `yaml:"in,omitempty" json:"in,omitempty"`
	Equals    any    `yaml:"equals,omitempty" json:"equals,omitempty"`
	HasEquals bool   `yaml:"-" json:"-"`
	Header    string `yaml:"header,omitempty" json:"header,omitempty"`
	MaxMS     *int   `yaml:"max_ms,omitempty" json:"max_ms,omitempty"`
	Evidence  string `yaml:"evidence,omitempty" json:"evidence,omitempty"` // a fact id
}

// MarshalJSON writes equals whenever HasEquals is set or Equals is not nil.
func (a Assertion) MarshalJSON() ([]byte, error) {
	type plain Assertion
	out := struct {
		plain
		Equals *any `json:"equals,omitempty"`
	}{plain: plain(a)}
	if a.HasEquals || a.Equals != nil {
		out.Equals = &a.Equals
	}
	return json.Marshal(out)
}

// UnmarshalJSON sets HasEquals when the equals key is present. Unknown keys are
// errors, and numbers are kept as json.Number so that no precision is lost.
func (a *Assertion) UnmarshalJSON(data []byte) error {
	type plain Assertion
	var out struct {
		plain
		Equals json.RawMessage `json:"equals"`
	}
	if err := decodeJSON(data, &out); err != nil {
		return fmt.Errorf("decode assertion: %w", err)
	}
	*a = Assertion(out.plain)
	if out.Equals != nil {
		a.HasEquals = true
		if err := decodeJSON(out.Equals, &a.Equals); err != nil {
			return fmt.Errorf("decode equals: %w", err)
		}
	}
	return nil
}

func decodeJSON(data []byte, into any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	return dec.Decode(into)
}
