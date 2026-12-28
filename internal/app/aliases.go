package app

import (
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// The types below are the domain types that appear in requests
// and results, so that surfaces need to import only this package.

type (
	// FactKind says what a fact is about.
	FactKind = knowledge.FactKind
	// Condition says when a fact applies.
	Condition = knowledge.Condition
	// Value is what a fact states.
	Value = knowledge.Value
	// Origin says how a fact was found.
	Origin = knowledge.Origin
	// Label is how much a fact can be trusted.
	Label = knowledge.Label
	// Evidence is what supports a fact.
	Evidence = knowledge.Evidence
	// SourceRef points at a place in the source.
	SourceRef = knowledge.SourceRef
	// Observation is what a run saw.
	Observation = knowledge.Observation
	// GapReason says why something is unknown.
	GapReason = knowledge.GapReason
	// Gap is something the code does not say.
	Gap = knowledge.Gap
	// Framework is the framework a project is built on.
	Framework = knowledge.Framework

	// Scenario is a sequence of API calls with checks.
	Scenario = scenario.Scenario
	// Step is one step of a scenario.
	Step = scenario.Step
	// ScenarioCall is the request a step sends.
	ScenarioCall = scenario.Request
	// Assertion is a check on a response.
	Assertion = scenario.Assertion
	// Run is one execution of a scenario.
	Run = runner.Run
	// RunState is where a run stands.
	RunState = runner.RunState
	// StepState is where a step of a run stands.
	StepState = runner.StepState
	// StepResult is the outcome of a step.
	StepResult = runner.StepResult
	// AssertionResult is the outcome of an assertion.
	AssertionResult = runner.AssertionResult
	// RecordedRequest is a request as it was sent.
	RecordedRequest = runner.RecordedRequest
)

// The labels, as surfaces print them.
const (
	LabelDeclared      = knowledge.LabelDeclared
	LabelDerived       = knowledge.LabelDerived
	LabelFrameworkRule = knowledge.LabelFrameworkRule
	LabelAgentTraced   = knowledge.LabelAgentTraced
	LabelNeedsReview   = knowledge.LabelNeedsReview
	LabelUserLimit     = knowledge.LabelUserLimit
)
