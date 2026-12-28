package postman

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// Input is what one export needs.
type Input struct {
	Scenario scenario.Scenario
	// Facts gives assertions their labels and requests their evidence. Without
	// it every assertion that cites something is labelled "Needs review".
	Facts scenario.FactSource
	// EnvironmentName and Environment describe the target. Both may be empty.
	// Secret references are never resolved.
	EnvironmentName string
	Environment     config.Environment
}

// Note is something the collection cannot represent exactly (RN-17).
type Note struct {
	StepID  string
	Feature string
	Message string
}

// File is one exported file. Name has no folder.
type File struct {
	Name string
	Data []byte
}

// Result holds the collection, then the environment file, and what was left
// out.
type Result struct {
	Files       []File
	Unsupported []Note
}

type builder struct {
	in    Input
	notes []Note
	env   []string // names used as {{env.name}}
	// generated are the values the current step sets before its request.
	generated []generated
}

func (b *builder) note(step, feature, message string) {
	n := Note{StepID: step, Feature: feature, Message: message}
	if !slices.Contains(b.notes, n) {
		b.notes = append(b.notes, n)
	}
}
