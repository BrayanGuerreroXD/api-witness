package runner

import (
	"fmt"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// meanings says what a failed assertion means for each label (RN-11).
var meanings = map[knowledge.Label]string{
	knowledge.LabelDeclared:      "the API does not do what its code says",
	knowledge.LabelDerived:       "the API does not do what was derived from its code",
	knowledge.LabelFrameworkRule: "the API does not follow the framework rule",
	knowledge.LabelAgentTraced:   "the explanation traced by the agent was wrong",
	knowledge.LabelNeedsReview:   "the guess was wrong",
	knowledge.LabelUserLimit:     "the answer was slower than the limit you set",
}

// diagnose explains a failed assertion to a person. It is given a result that
// is already masked.
func diagnose(result AssertionResult) string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s: expected %s, received %s.", subject(result), result.Expected, result.Received)
	if meaning, ok := meanings[result.Label]; ok {
		fmt.Fprintf(&out, " [%s] %s.", result.Label, strings.ToUpper(meaning[:1])+meaning[1:])
	}
	var places []string
	for _, e := range result.Evidence {
		if place := cite(e); place != "" {
			places = append(places, place)
		}
	}
	if len(places) > 0 {
		fmt.Fprintf(&out, " Evidence: %s.", strings.Join(places, "; "))
	}
	return out.String()
}

func subject(result AssertionResult) string {
	switch a := result.Assertion; {
	case a.Status != nil:
		return "status"
	case a.MaxMS != nil:
		return "duration"
	case a.Header != "":
		return "header " + a.Header
	default:
		return "body " + a.Body
	}
}

// cite names the place an evidence record points at.
func cite(e knowledge.Evidence) string {
	lines := func(s knowledge.SourceRef) string {
		if s.Path == "" {
			return ""
		}
		return fmt.Sprintf("%s:%d-%d", s.Path, s.StartLine, s.EndLine)
	}
	switch {
	case e.Source != nil:
		return lines(*e.Source)
	case e.Rule != nil:
		place := "rule " + e.Rule.ID
		if trigger := lines(e.Rule.Trigger); trigger != "" {
			place += " at " + trigger
		}
		return place
	case e.Contract != nil:
		return e.Contract.Path + "#" + e.Contract.Pointer
	case e.Trace != nil:
		return "trace " + e.Trace.ID
	}
	return ""
}
