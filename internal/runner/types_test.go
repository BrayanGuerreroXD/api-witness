package runner

import "testing"

func TestThereAreNineStepStates(t *testing.T) {
	seen := map[StepState]bool{}
	for _, state := range StepStates() {
		seen[state] = true
		if !state.Valid() {
			t.Errorf("%q is not valid", state)
		}
	}
	if len(seen) != 9 || StepState("done").Valid() {
		t.Errorf("unexpected states: %v", seen)
	}
}
