package cli

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

func (s *session) showCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "show <operation>",
		Short:   "Show the facts, evidence and gaps of one operation",
		Example: "  apiwitness show \"POST /api/users\"\n  apiwitness show GET /api/users/{id}",
		Args:    cobra.RangeArgs(1, 2),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			view, err := service.GetOperation(ctx, app.OperationRequest{
				ProjectID: project.ID, Operation: strings.Join(args, " "),
			})
			if err != nil {
				return err
			}
			return s.result(view, func(w io.Writer) { printOperation(w, view) })
		}),
	}
}

func printOperation(w io.Writer, view app.OperationView) {
	fmt.Fprintf(w, "%s %s\n", clean(view.Method), clean(view.Path))
	if view.Handler != "" {
		fmt.Fprintf(w, "Handler: %s\n", clean(view.Handler))
	}
	fmt.Fprintf(w, "%s, %s\n", count(view.Facts, "fact"), count(max(view.Gaps, len(view.GapDetails)), "gap"))
	sections := []struct {
		title string
		facts []app.FactView
	}{
		{"Declaration", view.Declaration}, {"Parameters", view.Parameters},
		{"Schema fields", view.SchemaFields}, {"Constraints", view.Constraints},
		{"Outcomes", view.Outcomes}, {"Response schemas", view.ResponseSchemas},
		{"Calls", view.Calls}, {"Authentication", view.Auth},
	}
	for _, section := range sections {
		if len(section.facts) == 0 {
			continue
		}
		fmt.Fprintf(w, "\n%s\n", section.title)
		for _, fact := range section.facts {
			printFact(w, fact)
		}
	}
	if len(view.GapDetails) > 0 {
		fmt.Fprintln(w, "\nGaps")
		for _, gap := range view.GapDetails {
			printGap(w, gap)
		}
	}
}

func printFact(w io.Writer, fact app.FactView) {
	marks := []string{}
	observations := fact.Observations
	if len(observations) == 0 && fact.Observation != nil {
		observations = []app.Observation{*fact.Observation}
	}
	for _, o := range observations {
		marks = append(marks, fmt.Sprintf("%s on %s %s", o.Result, o.Environment, o.At.Format("2006-01-02")))
	}
	if fact.Stale {
		marks = append(marks, "Stale")
	}
	if len(fact.Conflicts) > 0 {
		marks = append(marks, "Conflicts with "+strings.Join(fact.Conflicts, ", "))
	}
	if fact.Accepted {
		marks = append(marks, "Accepted")
	}
	line := "  [" + string(fact.Label) + "] " + strings.TrimSpace(fact.Subject+" "+describeValue(fact.Value))
	if len(marks) > 0 {
		line += " (" + strings.Join(marks, "; ") + ")"
	}
	fmt.Fprintf(w, "%s\n      id: %s\n", clean(line), clean(fact.ID))
	for _, evidence := range fact.Evidence {
		for _, place := range places(evidence) {
			fmt.Fprintf(w, "      evidence: %s\n", clean(place))
		}
	}
}

// places lists where one evidence record points.
func places(e app.EvidenceView) []string {
	var out []string
	add := func(refs ...app.SourceRef) {
		for _, ref := range refs {
			if at := location(ref); at != "" {
				out = append(out, at)
			}
		}
	}
	if e.Source != nil {
		add(*e.Source)
	}
	add(e.Parts...)
	if e.Rule != nil {
		out = append(out, "rule "+e.Rule.ID)
		add(e.Rule.Trigger)
	}
	if e.Contract != nil {
		out = append(out, e.Contract.Path+" "+e.Contract.Pointer)
	}
	if e.Trace != nil {
		out = append(out, "trace "+e.Trace.ID+" by "+e.Trace.Agent+", model "+e.Trace.Model)
		for _, assumption := range e.Trace.Assumptions {
			out = append(out, "assumed: "+assumption)
		}
		add(e.Trace.Citations...)
	}
	return out
}

// describeValue writes the fields of a value that are set.
func describeValue(v app.Value) string {
	var parts []string
	add := func(name, value string) {
		if value != "" {
			parts = append(parts, name+"="+value)
		}
	}
	add("method", v.Method)
	add("path", v.Path)
	add("location", v.Location)
	add("name", v.Name)
	add("type", v.Type)
	add("rule", v.Rule)
	for _, key := range slices.Sorted(maps.Keys(v.Args)) {
		add(key, v.Args[key])
	}
	add("enum", strings.Join(v.Enum, ","))
	if v.Required != nil {
		add("required", strconv.FormatBool(*v.Required))
	}
	if v.Nullable != nil {
		add("nullable", strconv.FormatBool(*v.Nullable))
	}
	add("condition", string(v.Condition))
	if v.Status != 0 {
		add("status", strconv.Itoa(v.Status))
	}
	add("schema", v.Schema)
	add("from", v.From)
	add("to", v.To)
	add("scheme", v.Scheme)
	return strings.Join(parts, " ")
}
