// Package postman exports a scenario as a Postman Collection v2.1 and an
// environment file that Newman can run.
//
// Scenario values reach the scripts only as one JSON data literal in front of a
// fixed program, so a scenario cannot add code to a script.
package postman

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// Build converts a scenario. It fails only when the scenario or environment
// cannot be turned into requests at all.
func Build(in Input) (Result, error) {
	s := in.Scenario
	fileName, err := scenario.FileName(s.ID)
	if err != nil {
		return Result{}, fmt.Errorf("export: %w", err)
	}
	if in.Environment.BaseURL != "" {
		if err := in.Environment.Validate(); err != nil {
			return Result{}, fmt.Errorf("export environment %q: %w", in.EnvironmentName, err)
		}
	}
	if in.Facts == nil {
		in.Facts = scenario.NewFacts(nil)
	}

	b := &builder{in: in}
	collection := Collection{
		Info: Info{Name: s.Name, Description: s.Purpose, Schema: schemaURL},
		Item: []Item{},
		Auth: auth(in.Environment.Auth),
	}
	labels := scenario.Validate(s, in.Facts).Labels
	for i, step := range s.Steps {
		count := len(step.Assert)
		if count > len(labels) {
			return Result{}, fmt.Errorf("export step %q: missing assertion labels", step.ID)
		}
		item, err := b.item(i, step, labels[:count])
		if err != nil {
			return Result{}, fmt.Errorf("export step %q: %w", step.ID, err)
		}
		labels = labels[count:]
		collection.Item = append(collection.Item, item)
	}

	b.note("", "limits", "the collection carries no time or size limit: a run stops a request after 30 seconds "+
		"(Newman: --timeout-request 30000) and cuts a response at 5 MB")

	envName := in.EnvironmentName
	if envName == "" {
		envName = "local"
	}
	files := []struct {
		name  string
		value any
	}{
		{strings.TrimSuffix(fileName, ".scenario.yaml") + ".postman_collection.json", collection},
		{safeName(envName) + ".postman_environment.json", b.environment(envName)},
	}
	var result Result
	for _, f := range files {
		data, err := encode(f.value)
		if err != nil {
			return Result{}, fmt.Errorf("encode %s: %w", f.name, err)
		}
		result.Files = append(result.Files, File{Name: f.name, Data: data})
	}

	result.Unsupported = b.notes
	return result, nil
}

// safeName keeps a name usable as part of a file name.
func safeName(name string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, name)
}

func encode(value any) ([]byte, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(value)
	return out.Bytes(), err
}
