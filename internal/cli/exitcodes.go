package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// The exit codes (CL-3).
const (
	ExitOK          = 0
	ExitFailed      = 1 // assertions failed, or the run did not pass
	ExitInvalid     = 2
	ExitBlocked     = 3
	ExitUnreachable = 4
	ExitInternal    = 5
)

// errorCodes gives the exit code of every app error code.
var errorCodes = map[string]int{
	app.CodeNotImplemented:   ExitInternal,
	app.CodeInvalidInput:     ExitInvalid,
	app.CodeValidationFailed: ExitInvalid,
	app.CodeNotFound:         ExitInvalid,
	app.CodeProjectNotFound:  ExitInvalid,
	app.CodeAlreadyExists:    ExitInvalid,
	app.CodeConflict:         ExitInvalid,
	app.CodeOutsideProject:   ExitBlocked,
	app.CodeBlockedByPolicy:  ExitBlocked,
	app.CodeUnreachable:      ExitUnreachable,
	app.CodeApprovalRequired: ExitBlocked,
	app.CodeApprovalExpired:  ExitBlocked,
	app.CodeConsentRequired:  ExitBlocked,
	app.CodeAgentUnavailable: ExitInvalid,
	app.CodeNewerDatabase:    ExitInternal,
	app.CodeBusy:             ExitInternal,
	app.CodeCancelled:        ExitFailed,
	app.CodeInternal:         ExitInternal,
}

// The run and step states the exit code depends on.
const (
	runPassed       = app.RunState("passed")
	runCancelled    = app.RunState("cancelled")
	stepAssertion   = app.StepState("assertion_failed")
	stepBlocked     = app.StepState("blocked")
	stepUnreachable = app.StepState("unreachable")
	stepTimeout     = app.StepState("timeout")
	stepRunnerError = app.StepState("runner_error")
)

// runExitCode gives the exit code of a finished run. When steps ended in
// different ways, a failed assertion wins, then policy, target and runner.
func runExitCode(run app.Run) int {
	if run.State == runPassed {
		return ExitOK
	}
	if run.State == runCancelled {
		return ExitFailed
	}
	states := map[app.StepState]bool{}
	for _, step := range run.Steps {
		states[step.State] = true
	}
	switch {
	case states[stepAssertion]:
		return ExitFailed
	case states[stepBlocked]:
		return ExitBlocked
	case states[stepUnreachable] || states[stepTimeout]:
		return ExitUnreachable
	case states[stepRunnerError]:
		return ExitInternal
	default:
		return ExitFailed
	}
}

// exitStatus ends a command with a code after its result was printed.
type exitStatus struct{ code int }

func (e exitStatus) Error() string { return fmt.Sprintf("exit status %d", e.code) }

func status(code int) error {
	if code == ExitOK {
		return nil
	}
	return exitStatus{code: code}
}

// describe turns an error into what is reported and the exit code. Errors
// raised before a command started come from the command line itself.
func describe(err error, started bool) (app.Error, int) {
	var failure app.Error
	if errors.As(err, &failure) {
		code, known := errorCodes[failure.Code]
		if !known {
			code = ExitInternal
		}
		return failure, code
	}
	switch {
	case !started:
		return app.Error{Code: app.CodeInvalidInput, Message: err.Error(), Hint: "see apiwitness --help"}, ExitInvalid
	case errors.Is(err, context.Canceled):
		return app.Error{Code: app.CodeCancelled, Message: "cancelled"}, ExitFailed
	default:
		return app.Error{Code: app.CodeInternal, Message: err.Error()}, ExitInternal
	}
}

func invalid(message, hint string) error {
	return app.Error{Code: app.CodeInvalidInput, Message: message, Hint: hint}
}
