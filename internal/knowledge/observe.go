package knowledge

import "time"

// Run identifies the step of a run that received a response.
type Run struct {
	RunID       string
	StepID      string
	Operation   string // see OperationID
	Environment string
	At          time.Time
}

// Observe records what a run showed about a fact. Only an outcome of the same
// operation under the condition of the step can be confirmed or contradicted
// (KM-7). The observation keeps its environment and date (KM-8). The second
// result is false, and the fact unchanged, when the run says nothing about it:
// another kind, operation or condition, no response status, or a run without
// id, environment or time.
func Observe(f Fact, stepCondition Condition, status int, run Run) (Fact, bool) {
	if f.Kind != KindOutcome || f.Operation != run.Operation || f.Value.Condition != stepCondition ||
		status < 100 || status > 599 ||
		run.RunID == "" || run.Environment == "" || run.At.IsZero() {
		return f, false
	}
	result := ResultContradicted
	if status == f.Value.Status {
		result = ResultConfirmed
	}
	f.Observation = &Observation{
		Result: result, RunID: run.RunID, StepID: run.StepID,
		Environment: run.Environment, At: run.At, ObservedStatus: status,
	}
	return f, true
}
