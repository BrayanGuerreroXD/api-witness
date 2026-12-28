package knowledge

import (
	"testing"
	"time"
)

func TestObserve(t *testing.T) {
	run := Run{RunID: "r1", StepID: "s1", Operation: "POST /a", Environment: "local", At: time.Unix(1, 0).UTC()}
	other := run
	other.Operation = "GET /a"
	nowhere := run
	nowhere.Environment = ""
	tests := []struct {
		name      string
		condition Condition
		status    int
		run       Run
		want      ObservationResult // empty: nothing observed
	}{
		{"confirmed", ConditionConflict, 409, run, ResultConfirmed},
		{"contradicted", ConditionConflict, 500, run, ResultContradicted},
		{"other condition", ConditionSuccess, 409, run, ""},
		{"other operation", ConditionConflict, 409, other, ""},
		{"no response", ConditionConflict, 0, run, ""},
		{"no environment", ConditionConflict, 409, nowhere, ""},
	}
	for _, tt := range tests {
		got, ok := Observe(outcome(ConditionConflict, 409), tt.condition, tt.status, tt.run)
		if ok != (tt.want != "") || (got.Observation != nil) != ok {
			t.Errorf("%s: observed = %v", tt.name, ok)
			continue
		}
		if ok && (got.Observation.Result != tt.want || got.Observation.Environment != "local" ||
			!got.Observation.At.Equal(run.At) || got.Observation.ObservedStatus != tt.status) {
			t.Errorf("%s: %+v", tt.name, got.Observation)
		}
	}
	if _, ok := Observe(Fact{Kind: KindCall, Operation: "POST /a"}, "", 200, run); ok {
		t.Error("a call fact was observed")
	}
}
