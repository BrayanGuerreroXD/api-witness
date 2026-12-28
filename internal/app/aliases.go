package app

import (
	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/runner"
	"github.com/brayanguerrero/apiwitness/internal/scenario"
)

// The domain types that appear in requests and results, so that surfaces need
// to import only this package.
type (
	FactKind    = knowledge.FactKind
	Condition   = knowledge.Condition
	Value       = knowledge.Value
	Origin      = knowledge.Origin
	Label       = knowledge.Label
	Evidence    = knowledge.Evidence
	SourceRef   = knowledge.SourceRef
	Observation = knowledge.Observation
	GapReason   = knowledge.GapReason
	Gap         = knowledge.Gap
	Framework   = knowledge.Framework

	Scenario        = scenario.Scenario
	Step            = scenario.Step
	ScenarioCall    = scenario.Request
	Assertion       = scenario.Assertion
	Run             = runner.Run
	RunState        = runner.RunState
	StepState       = runner.StepState
	StepResult      = runner.StepResult
	AssertionResult = runner.AssertionResult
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
