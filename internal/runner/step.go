package runner

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// step runs one step and fills its result. A defect of ApiWitness ends the step
// and not the program, so that cleanup still runs.
func (e *execution) step(ctx context.Context, step scenario.Step, result *StepResult) (observation *StepObservation) {
	result.StartedAt = e.runner.options.Now().UTC()
	started := time.Now()
	defer func() {
		if defect := recover(); defect != nil {
			observation = nil
			result.State, result.Message = StateRunnerError, fmt.Sprintf("defect in ApiWitness: %v", defect)
		}
		result.DurationMS = time.Since(started).Milliseconds()
	}()

	request, assertions, err := e.resolve(step)
	if err != nil {
		result.State, result.Message = StateSkipped, err.Error()
		return nil
	}
	out, err := buildRequest(e.base, step.Operation, request, e.auth)
	switch {
	case errors.Is(err, errMissing):
		result.State, result.Message = StateSkipped, err.Error()
		return nil
	case errors.Is(err, ErrBlocked):
		result.State, result.Message = StateBlocked, err.Error()
		return nil
	case err != nil:
		result.State, result.Message = StateRunnerError, err.Error()
		return nil
	}
	learnRequest(e.redactor, out, request.Path)
	result.Request = &RecordedRequest{
		Method: out.method, URL: out.url.String(), Headers: out.header, Body: string(out.body),
	}

	timed, cancel := context.WithTimeout(ctx, e.runner.options.Timeout)
	defer cancel()
	sent := time.Now()
	reply, problem := e.sender.send(ctx, timed, out)
	if problem != nil {
		result.State, result.Message = problem.state, problem.message
		return nil
	}
	got := newAnswer(reply, time.Since(sent))
	e.redactor.LearnBody(string(reply.body))
	result.Response = record(e.redactor, reply)

	observation = &StepObservation{
		StepID: step.ID, Environment: e.input.EnvironmentName, Operation: step.Operation,
		Condition: step.Condition, Status: reply.status, At: result.StartedAt,
	}
	unreadable := e.assert(step, assertions, got, result, observation)
	// Extraction is done even when an assertion failed, so that cleanup has
	// the values it needs.
	if err := e.extract(step, got, result); err != nil && unreadable == nil {
		unreadable = err
	}
	switch {
	case slices.ContainsFunc(result.Assertions, func(a AssertionResult) bool { return !a.Passed && a.Expected != "" }):
		result.State = StateAssertionFailed
	case unreadable != nil:
		result.State, result.Message = StateInvalidResponse, unreadable.Error()
	default:
		result.State = StatePassed
	}
	return observation
}

// assert judges every assertion and returns why the body could not be read.
func (e *execution) assert(step scenario.Step, resolved []scenario.Assertion, got answer,
	result *StepResult, observation *StepObservation) (unreadable error) {
	for i, assertion := range resolved {
		outcome := evaluate(assertion, got)
		entry := AssertionResult{
			Assertion: cloneAssertion(step.Assert[i]), Passed: outcome.passed,
			Expected: outcome.expected, Received: outcome.received,
		}
		if annotator := e.runner.options.Annotator; annotator != nil {
			entry.Label, entry.Evidence = annotator.Annotate(step, i)
		}
		if outcome.unreadable != nil {
			unreadable = outcome.unreadable
			entry.Message = "not checked: " + outcome.unreadable.Error()
		} else if assertion.Evidence != "" {
			observation.Assertions = append(observation.Assertions,
				CitedAssertion{FactID: assertion.Evidence, Passed: outcome.passed})
		}
		result.Assertions = append(result.Assertions, entry)
	}
	return unreadable
}

// extract reads the values later steps need. It returns the first one that is
// not there.
func (e *execution) extract(step scenario.Step, got answer, result *StepResult) (missing error) {
	for _, name := range slices.Sorted(maps.Keys(step.Extract)) {
		value, err := extractValue(step.Extract[name], got)
		if err != nil {
			if missing == nil {
				missing = fmt.Errorf("extract %q: %w", name, err)
			}
			continue
		}
		if e.redactor.Sensitive(name) {
			e.redactor.Learn(text(value))
		}
		e.input.Resolver.Set(name, value)
		if result.Extracted == nil {
			result.Extracted = map[string]any{}
		}
		result.Extracted[name] = value
	}
	return missing
}
