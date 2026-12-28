package scenario

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/schemas"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// maxProblems bounds the list of problems of one file.
const maxProblems = 20

// assertionSubjects are the keys that say what an assertion is about, in the
// order of the branches of the schema.
var assertionSubjects = []string{"status", "body", "header", "max_ms"}

// checkSchema validates the document against the scenario JSON Schema.
func checkSchema(doc *Document, value any) ([]Problem, error) {
	data, err := schemas.FS.ReadFile(schemas.ScenarioV1)
	if err != nil {
		return nil, fmt.Errorf("read the scenario schema: %w", err)
	}
	parsed, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse the scenario schema: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemas.ScenarioV1, parsed); err != nil {
		return nil, fmt.Errorf("load the scenario schema: %w", err)
	}
	schema, err := compiler.Compile(schemas.ScenarioV1)
	if err != nil {
		return nil, fmt.Errorf("compile the scenario schema: %w", err)
	}
	err = schema.Validate(value)
	var invalid *jsonschema.ValidationError
	switch {
	case err == nil:
		return nil, nil
	case !errors.As(err, &invalid):
		return nil, fmt.Errorf("validate the scenario: %w", err)
	}
	c := &collector{doc: doc, value: value}
	c.collect(invalid)
	slices.SortStableFunc(c.problems, func(a, b Problem) int { return a.Line - b.Line })
	c.problems = slices.Compact(c.problems)
	return c.problems[:min(len(c.problems), maxProblems)], nil
}

type collector struct {
	doc      *Document
	value    any
	problems []Problem
}

func (c *collector) add(path, format string, args ...any) {
	p := c.doc.lines[path]
	if p.line == 0 {
		p.line, p.col = c.doc.Line(path), 1
	}
	text := fmt.Sprintf(format, args...)
	if path != "" {
		text = path + ": " + text
	}
	c.problems = append(c.problems, Problem{Line: p.line, Column: p.col, Path: path, Message: text})
}

func (c *collector) collect(e *jsonschema.ValidationError) {
	path, value := c.locate(e.InstanceLocation)
	switch k := e.ErrorKind.(type) {
	case *kind.AdditionalProperties:
		for _, key := range k.Properties {
			c.add(joinKey(path, key), "unknown key %q", key)
		}
		return
	case *kind.OneOf:
		c.assertion(e, path, value)
		return
	case *kind.AnyOf:
		var keys []string
		for _, cause := range e.Causes {
			if required, ok := cause.ErrorKind.(*kind.Required); ok {
				keys = append(keys, required.Missing...)
			}
		}
		c.add(path, "one of %s is required", strings.Join(keys, ", "))
		return
	}
	if len(e.Causes) == 0 {
		c.add(path, "%s", reason(e))
		return
	}
	for _, cause := range e.Causes {
		c.collect(cause)
	}
}

// reason returns the text of an error that has no causes.
func reason(e *jsonschema.ValidationError) string {
	text := e.Error()
	if _, after, ok := strings.Cut(text, "at '"); ok {
		if _, msg, ok := strings.Cut(after, "': "); ok {
			return msg
		}
	}
	return text
}

// assertion reports only the problems of the form the author meant.
func (c *collector) assertion(e *jsonschema.ValidationError, path string, value any) {
	m, _ := value.(map[string]any)
	var present []string
	for _, subject := range assertionSubjects {
		if _, ok := m[subject]; ok {
			present = append(present, subject)
		}
	}
	if len(present) != 1 {
		for key := range m {
			if !slices.Contains(append([]string{"exists", "type", "in", "equals", "evidence"}, assertionSubjects...), key) {
				c.add(joinKey(path, key), "unknown key %q", key)
			}
		}
		c.add(path, "an assertion needs exactly one of status, body, header or max_ms")
		return
	}
	branch := slices.Index(assertionSubjects, present[0])
	for _, cause := range e.Causes {
		ref := cause.SchemaURL
		name := "/oneOf/" + strconv.Itoa(branch)
		if strings.HasSuffix(ref, name) || strings.Contains(ref, name+"/") {
			c.collect(cause)
			return
		}
	}
	c.add(path, "invalid %s assertion", present[0])
}

// locate turns a location of the validator into a document path and its value.
func (c *collector) locate(location []string) (string, any) {
	path, value := "", c.value
	for _, step := range location {
		switch v := value.(type) {
		case []any:
			i, err := strconv.Atoi(step)
			if err != nil || i < 0 || i >= len(v) {
				return path, value
			}
			path, value = fmt.Sprintf("%s[%d]", path, i), v[i]
		case map[string]any:
			path, value = joinKey(path, step), v[step]
		}
	}
	return path, value
}
