package cli

import (
	"fmt"
	"io"

	"github.com/brayanguerrero/apiwitness/internal/app"
)

func printPlan(w io.Writer, plan app.RunPlan) {
	fmt.Fprintf(w, "Scenario:    %s (%s)\n", clean(plan.ScenarioName), clean(plan.ScenarioID))
	fmt.Fprintf(w, "Environment: %s\n", clean(plan.Environment))
	fmt.Fprintf(w, "Address:     %s\n", clean(plan.BaseURL))
	fmt.Fprintf(w, "Requests:    %d\n", len(plan.Requests))
	for i, request := range plan.Requests {
		fmt.Fprintf(w, "  %d. %s %s\n", i+1, clean(request.Method), clean(request.URL))
	}
	fmt.Fprintf(w, "Unproven assertions: %d\n", len(plan.Unproven))
	for _, a := range plan.Unproven {
		fmt.Fprintf(w, "  [%s] step %s assertion %d\n", clean(string(a.Label)), clean(a.StepID), a.Index+1)
	}
}

// printRun prints the result of a run.
func (s *session) printRun(view app.RunView) error {
	paint := s.painter()
	run := *view.Run
	colourOf := func(passed bool) string {
		if passed {
			return green
		}
		return red
	}
	return s.result(view, func(w io.Writer) {
		for _, step := range run.Steps {
			colour := colourOf(step.State == "passed")
			if step.State == "skipped" || step.State == "cancelled" {
				colour = yellow
			}
			fmt.Fprintf(w, "%s  %s  %s\n", paint(colour, clean(string(step.State))), clean(step.StepID), clean(step.Operation))
			if step.Message != "" {
				fmt.Fprintf(w, "    %s\n", clean(step.Message))
			}
			for _, a := range step.Assertions {
				if a.Passed {
					continue
				}
				fmt.Fprintf(w, "    [%s] expected %s, received %s %s\n", clean(string(a.Label)),
					clean(a.Expected), clean(a.Received), clean(a.Message))
				for _, evidence := range a.Evidence {
					for _, place := range places(app.EvidenceView{Evidence: evidence}) {
						fmt.Fprintf(w, "      evidence: %s\n", clean(place))
					}
				}
			}
		}
		fmt.Fprintf(w, "Run %s: %s\n", clean(run.ID), paint(colourOf(run.State == runPassed), clean(string(run.State))))
	})
}
