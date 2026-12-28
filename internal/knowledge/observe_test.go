package knowledge

import (
	"maps"
	"testing"
	"time"
)

func TestAC_KM_7_ObserveJudgesAlternativesTogether(t *testing.T) {
	run := Run{RunID: "r1", StepID: "s1", Operation: "POST /a", Environment: "local", At: time.Unix(1, 0).UTC()}
	other := run
	other.Operation = "GET /a"
	nowhere := run
	nowhere.Environment = ""
	facts := []Fact{
		outcome(ConditionSuccess, 200), outcome(ConditionSuccess, 201),
		outcome(ConditionConflict, 409), {Kind: KindCall, Operation: "POST /a"},
	}
	tests := []struct {
		name      string
		condition Condition
		status    int
		run       Run
		want      map[int]ObservationResult // by status of the observed facts
	}{
		{"one alternative matches", ConditionSuccess, 201, run, map[int]ObservationResult{201: ResultConfirmed}},
		{"none matches", ConditionSuccess, 500, run,
			map[int]ObservationResult{200: ResultContradicted, 201: ResultContradicted}},
		{"single outcome", ConditionConflict, 409, run, map[int]ObservationResult{409: ResultConfirmed}},
		{"other condition", ConditionNotFound, 404, run, nil},
		{"other operation", ConditionSuccess, 200, other, nil},
		{"no response", ConditionSuccess, 0, run, nil},
		{"no environment", ConditionSuccess, 200, nowhere, nil},
	}
	for _, tt := range tests {
		got := map[int]ObservationResult{}
		for _, f := range Observe(facts, tt.condition, tt.status, tt.run) {
			o := f.Observation
			if o.Environment != "local" || !o.At.Equal(run.At) || o.ObservedStatus != tt.status {
				t.Errorf("%s: %+v", tt.name, o)
			}
			got[f.Value.Status] = o.Result
		}
		if !maps.Equal(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
	for _, f := range facts {
		if f.Observation != nil {
			t.Fatal("input was modified")
		}
	}
}
