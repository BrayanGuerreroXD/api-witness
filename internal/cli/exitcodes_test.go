package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
)

func TestAC_CL_3_EveryExitCode(t *testing.T) {
	tests := []struct {
		code string
		exit int
	}{
		{app.CodeNotImplemented, 5},
		{app.CodeInvalidInput, 2},
		{app.CodeValidationFailed, 2},
		{app.CodeNotFound, 2},
		{app.CodeProjectNotFound, 2},
		{app.CodeAlreadyExists, 2},
		{app.CodeConflict, 2},
		{app.CodeOutsideProject, 3},
		{app.CodeBlockedByPolicy, 3},
		{app.CodeUnreachable, 4},
		{app.CodeApprovalRequired, 3},
		{app.CodeApprovalExpired, 3},
		{app.CodeConsentRequired, 3},
		{app.CodeAgentUnavailable, 2},
		{app.CodeNewerDatabase, 5},
		{app.CodeBusy, 5},
		{app.CodeCancelled, 1},
		{app.CodeInternal, 5},
		{"something_new", 5},
	}
	if len(errorCodes) != len(tests)-1 {
		t.Errorf("the table has %d codes, the map %d", len(tests)-1, len(errorCodes))
	}
	for _, tt := range tests {
		f := newFake()
		f.err = fmt.Errorf("wrapped: %w", app.Error{Code: tt.code, Message: "m", Hint: "h"})
		got := f.do(t, invocation{args: []string{"ops", "--json"}})
		var document struct {
			Version int       `json:"version"`
			Error   app.Error `json:"error"`
		}
		if err := json.Unmarshal([]byte(got.stderr), &document); err != nil {
			t.Fatalf("%s: %q: %v", tt.code, got.stderr, err)
		}
		if got.code != tt.exit || got.stdout != "" || document.Version != 1 ||
			document.Error != (app.Error{Code: tt.code, Message: "m", Hint: "h"}) {
			t.Errorf("%s: want exit %d, got %+v", tt.code, tt.exit, got)
		}
	}
	plain := newFake()
	plain.err = errors.New("boom")
	if got := plain.do(t, invocation{args: []string{"ops"}}); got.code != ExitInternal {
		t.Errorf("plain error: %+v", got)
	}
}

func TestAC_CL_3_RunStates(t *testing.T) {
	tests := []struct {
		run  runner.RunState
		step runner.StepState
		exit int
	}{
		{runner.RunPassed, runner.StatePassed, 0},
		{runner.RunFailed, runner.StateAssertionFailed, 1},
		{runner.RunFailed, runner.StateInvalidResponse, 1},
		{runner.RunFailed, runner.StateSkipped, 1},
		{runner.RunCancelled, runner.StateCancelled, 1},
		{runner.RunFailed, runner.StateBlocked, 3},
		{runner.RunFailed, runner.StateUnreachable, 4},
		{runner.RunFailed, runner.StateTimeout, 4},
		{runner.RunFailed, runner.StateRunnerError, 5},
	}
	for _, tt := range tests {
		view := finished(string(tt.run), string(tt.step))
		if got := runExitCode(*view.Run); got != tt.exit {
			t.Errorf("%s/%s: exit %d, want %d", tt.run, tt.step, got, tt.exit)
		}
	}
}

func TestDoctorFailsWithItsChecks(t *testing.T) {
	for _, args := range [][]string{{"doctor"}, {"doctor", "--json"}} {
		f := newFake()
		f.unhealthy = true
		if got := f.do(t, invocation{args: args}); got.code != ExitFailed || got.stdout == "" {
			t.Errorf("%v: %+v", args, got)
		}
	}
}
