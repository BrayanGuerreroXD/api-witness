// Package investigate checks an agent's explanation of a gap against the
// sources of the project. The checker uses no AI and prefers to reject: an
// accepted trace means the cited code exists and the steps connect, never that
// the reasoning is right.
package investigate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/lexer"
	"github.com/goccy/go-yaml/parser"
	"github.com/goccy/go-yaml/token"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/brayanguerrero/apiwitness/schemas"
)

// Limits of one submitted trace (IN-1).
const (
	MaxTraceBytes = 256 << 10
	MaxSteps      = 50
)

// The relations of a step.
const (
	RelCalls      = "calls"
	RelImplements = "implements"
	RelInjects    = "injects"
	RelThrows     = "throws"
	RelHandledBy  = "handled_by"
	RelReturns    = "returns"
	RelValidates  = "validates"
)

// Trace is the explanation an agent submits.
type Trace struct {
	GapID       string     `json:"gap_id"`
	Conclusion  Conclusion `json:"conclusion"`
	Steps       []Step     `json:"steps"`
	Assumptions []string   `json:"assumptions,omitempty"`
}

// Conclusion is what the agent says the steps show.
type Conclusion struct {
	Kind      string `json:"kind"`
	Operation string `json:"operation"`
	Condition string `json:"condition,omitempty"`
	Status    int    `json:"status,omitempty"`
	Schema    string `json:"schema,omitempty"`
	From      string `json:"from,omitempty"`
	To        string `json:"to,omitempty"`
}

// Step is one link of the explanation and the code that shows it.
type Step struct {
	From     string   `json:"from"`
	To       string   `json:"to"`
	Relation string   `json:"relation"`
	Cite     Citation `json:"cite"`
}

// Citation points at lines of a project file and quotes them.
type Citation struct {
	Path  string `json:"path"`
	Lines []int  `json:"lines"` // first and last line, from 1
	Quote string `json:"quote"`
}

// Decode reads a trace written as JSON, or as YAML for people. Unknown and
// repeated keys, several documents and YAML anchors or aliases are errors, as
// is a trace that does not match the schema or passes the size limits.
func Decode(data []byte) (Trace, error) {
	if len(data) > MaxTraceBytes {
		return Trace{}, fmt.Errorf("the trace is %d bytes; the limit is %d", len(data), MaxTraceBytes)
	}
	trimmed := bytes.TrimSpace(data)
	var document []byte
	var err error
	if len(trimmed) > 0 && trimmed[0] == '{' {
		document, err = trimmed, uniqueKeys(trimmed)
	} else {
		document, err = fromYAML(data)
	}
	if err != nil {
		return Trace{}, fmt.Errorf("read the trace: %w", err)
	}
	if err := checkShape(document); err != nil {
		return Trace{}, err
	}
	var t Trace
	dec := json.NewDecoder(bytes.NewReader(document))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		return Trace{}, fmt.Errorf("read the trace: %w", err)
	}
	return t, nil
}

func fromYAML(data []byte) ([]byte, error) {
	for _, tk := range lexer.Tokenize(string(data)) {
		if tk.Type == token.AnchorType || tk.Type == token.AliasType {
			return nil, errors.New("YAML anchors and aliases are not allowed")
		}
	}
	file, err := parser.ParseBytes(data, 0)
	if err != nil {
		return nil, err
	}
	if len(file.Docs) != 1 {
		return nil, errors.New("a trace is exactly one document")
	}
	var value any
	if err := yaml.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	return json.Marshal(value)
}

// uniqueKeys rejects repeated keys and data after the value, which the
// standard decoder accepts silently.
func uniqueKeys(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	var walk func(depth int) error
	walk = func(depth int) error {
		tk, err := dec.Token()
		if err != nil {
			return err
		}
		delim, ok := tk.(json.Delim)
		if !ok {
			return nil
		}
		if depth > 16 {
			return errors.New("the trace is nested too deeply")
		}
		seen := map[string]bool{}
		for dec.More() {
			if delim == '{' {
				key, err := dec.Token()
				if err != nil {
					return err
				}
				name := fmt.Sprint(key)
				if seen[name] {
					return fmt.Errorf("the key %q is repeated", short(name))
				}
				seen[name] = true
			}
			if err := walk(depth + 1); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	}
	if err := walk(0); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after the trace")
	}
	return nil
}

// checkShape validates a JSON document against schemas/trace.v1.json and the
// size limits.
func checkShape(document []byte) error {
	if len(document) > MaxTraceBytes {
		return fmt.Errorf("the trace is larger than %d bytes", MaxTraceBytes)
	}
	raw, err := schemas.FS.ReadFile(schemas.TraceV1)
	if err != nil {
		return fmt.Errorf("read the trace schema: %w", err)
	}
	parsed, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("parse the trace schema: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemas.TraceV1, parsed); err != nil {
		return fmt.Errorf("load the trace schema: %w", err)
	}
	schema, err := compiler.Compile(schemas.TraceV1)
	if err != nil {
		return fmt.Errorf("compile the trace schema: %w", err)
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(document))
	if err != nil {
		return fmt.Errorf("read the trace: %w", err)
	}
	if err := schema.Validate(value); err != nil {
		return fmt.Errorf("the trace does not match the schema: %w", err)
	}
	object, _ := value.(map[string]any)
	if steps, _ := object["steps"].([]any); len(steps) > MaxSteps {
		return fmt.Errorf("the trace has %d steps; the limit is %d", len(steps), MaxSteps)
	}
	return nil
}

// short bounds a text of the trace that a message repeats.
func short(s string) string {
	if r := []rune(s); len(r) > 120 {
		return string(r[:120]) + "..."
	}
	return s
}
