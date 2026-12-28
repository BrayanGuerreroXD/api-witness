package knowledge

import (
	"slices"
	"time"
)

// Run identifies the step of a run that received a response.
type Run struct {
	RunID       string
	StepID      string
	Operation   string // see OperationID
	Environment string
	At          time.Time
}

// Observe records what a run showed about the outcomes of its operation under
// the condition of the step (KM-7), and returns the facts it says something
// about, each with its new observation. The facts given are not modified.
//
// Outcomes of one condition may be alternatives, such as two success statuses,
// so they are judged as a group: when any of them states the received status,
// those are confirmed and the others are left as they were; when none does,
// all of them are contradicted. The observation keeps its environment and date
// (KM-8). The result is empty for facts of another kind, operation or
// condition, without a response status, or for a run without id, environment
// or time.
func Observe(facts []Fact, stepCondition Condition, status int, run Run) []Fact {
	if status < 100 || status > 599 || run.RunID == "" || run.Environment == "" || run.At.IsZero() {
		return nil
	}
	group := slices.DeleteFunc(slices.Clone(facts), func(f Fact) bool {
		return f.Kind != KindOutcome || f.Operation != run.Operation || f.Value.Condition != stepCondition
	})
	matches := func(f Fact) bool { return f.Value.Status == status }
	result := ResultContradicted
	if slices.ContainsFunc(group, matches) {
		result = ResultConfirmed
		group = slices.DeleteFunc(group, func(f Fact) bool { return !matches(f) })
	}
	for i := range group {
		group[i].Observation = &Observation{
			Result: result, RunID: run.RunID, StepID: run.StepID,
			Environment: run.Environment, At: run.At, ObservedStatus: status,
		}
	}
	return group
}
