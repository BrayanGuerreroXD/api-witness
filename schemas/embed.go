// Package schemas exposes the JSON Schemas (draft 2020-12) of the documents
// ApiWitness reads and writes.
package schemas

import "embed"

// The file names inside FS.
const (
	FactsV1    = "facts.v1.json"
	TraceV1    = "trace.v1.json"
	ScenarioV1 = "scenario.v1.json"
)

// FS holds every schema.
//
//go:embed facts.v1.json trace.v1.json scenario.v1.json
var FS embed.FS
