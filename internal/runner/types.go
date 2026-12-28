// Package runner runs scenarios against an API that is already running and
// records what happened.
package runner

import (
	"slices"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// StepState is how a step ended. Each step ends in exactly one.
type StepState string

// The nine step states.
const (
	StatePassed          StepState = "passed"
	StateAssertionFailed StepState = "assertion_failed"
	StateUnreachable     StepState = "unreachable"
	StateTimeout         StepState = "timeout"
	StateBlocked         StepState = "blocked"
	StateInvalidResponse StepState = "invalid_response"
	StateSkipped         StepState = "skipped"
	StateCancelled       StepState = "cancelled"
	StateRunnerError     StepState = "runner_error"
)

// StepStates returns every step state.
func StepStates() []StepState {
	return []StepState{
		StatePassed, StateAssertionFailed, StateUnreachable, StateTimeout, StateBlocked,
		StateInvalidResponse, StateSkipped, StateCancelled, StateRunnerError,
	}
}

// Valid reports whether s is a known state.
func (s StepState) Valid() bool { return slices.Contains(StepStates(), s) }

// RunState summarises a whole run.
type RunState string

// The run states. A run fails when a step ended in a state other than passed or
// skipped, or when a step that is not marked always was skipped because a value
// it needs is missing. A skipped always step alone does not fail a run.
const (
	RunRunning   RunState = "running"
	RunPassed    RunState = "passed"
	RunFailed    RunState = "failed"
	RunCancelled RunState = "cancelled"
)

// Run is one execution of a scenario. It is stored only after masking.
type Run struct {
	ID           string       `json:"id"`
	ScenarioID   string       `json:"scenario_id"`
	ScenarioHash string       `json:"scenario_hash"`
	Environment  string       `json:"environment"`
	BaseURL      string       `json:"base_url"`
	State        RunState     `json:"state"`
	StartedAt    time.Time    `json:"started_at"`
	FinishedAt   time.Time    `json:"finished_at,omitzero"`
	Steps        []StepResult `json:"steps,omitempty"`
}

// StepResult is what happened in one step.
type StepResult struct {
	StepID     string              `json:"step_id"`
	Operation  string              `json:"operation"`
	Condition  knowledge.Condition `json:"condition,omitempty"`
	Always     bool                `json:"always,omitempty"`
	State      StepState           `json:"state"`
	Message    string              `json:"message,omitempty"` // diagnosis for a person
	StartedAt  time.Time           `json:"started_at,omitzero"`
	DurationMS int64               `json:"duration_ms,omitempty"`
	Request    *RecordedRequest    `json:"request,omitempty"`
	Response   *RecordedResponse   `json:"response,omitempty"`
	Assertions []AssertionResult   `json:"assertions,omitempty"`
	Extracted  map[string]any      `json:"extracted,omitempty"`
}

// AssertionResult is the outcome of one assertion, with its label and evidence.
type AssertionResult struct {
	Assertion scenario.Assertion   `json:"assertion"`
	Passed    bool                 `json:"passed"`
	Expected  string               `json:"expected,omitempty"`
	Received  string               `json:"received,omitempty"`
	Label     knowledge.Label      `json:"label"`
	Evidence  []knowledge.Evidence `json:"evidence,omitempty"` // records of the cited fact
	Message   string               `json:"message,omitempty"`
}

// RecordedRequest is a request as sent.
type RecordedRequest struct {
	Method    string              `json:"method"`
	URL       string              `json:"url"`
	Headers   map[string][]string `json:"headers,omitempty"`
	Body      string              `json:"body,omitempty"`
	Truncated bool                `json:"truncated,omitempty"`
}

// RecordedResponse is a response as received.
type RecordedResponse struct {
	Status    int                 `json:"status"`
	Headers   map[string][]string `json:"headers,omitempty"`
	Body      string              `json:"body,omitempty"`
	Truncated bool                `json:"truncated,omitempty"` // the body was cut at the size limit
}
