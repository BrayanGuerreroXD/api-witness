package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

const (
	begin = "<!-- results:begin -->"
	end   = "<!-- results:end -->"
)

// armTotals sums the runs of one arm.
type armTotals struct {
	runs          int
	score         score
	cost, seconds float64
}

func (a *armTotals) add(r record, s score) {
	a.runs++
	a.score.Fields = a.score.Fields.add(s.Fields)
	a.score.Statuses = a.score.Statuses.add(s.Statuses)
	a.score.Rules = a.score.Rules.add(s.Rules)
	a.cost += r.Cost
	a.seconds += r.Seconds
}

// writeReport puts the results between the markers of the report.
func writeReport(o options, truths []truth) error {
	records, err := loadRecords(o.out)
	if err != nil {
		return err
	}
	old, err := os.ReadFile(o.report)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read the report: %w", err)
	}
	text := strings.ReplaceAll(string(old), "\r\n", "\n")
	before, rest, found := strings.Cut(text, begin)
	after := ""
	if found {
		_, after, _ = strings.Cut(rest, end)
	} else if before != "" {
		before += "\n"
	}
	text = before + begin + "\n\n" + results(truths, records, o.reps) + end + after
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if err := os.WriteFile(o.report, []byte(text), 0o600); err != nil {
		return fmt.Errorf("write the report: %w", err)
	}
	return nil
}

var arms = []string{armAlone, armWith}

func results(truths []truth, records map[string]record, reps int) string {
	if len(records) == 0 {
		return "No run has been made yet.\n\n"
	}
	var out, endpoints, invented, problems strings.Builder
	totals := map[string]*armTotals{armAlone: {}, armWith: {}}
	models := map[string]bool{}
	pairs, unused, changed, fake := 0, 0, 0, false
	for _, p := range plan(truths, reps) {
		scores, have := map[string]score{}, map[string]record{}
		for _, arm := range arms {
			r, ok := records[recordName(p.truth.ID, arm, p.rep)]
			if !ok {
				continue
			}
			models[r.Model] = true
			fake = fake || r.Agent == "fake"
			if r.Truth != p.truth.hash {
				changed++
			}
			if arm == armWith && !usedServer(r) {
				unused++
			}
			a, err := parseAnswer(r.Answer)
			if r.Status != "ok" || err != nil {
				fmt.Fprintf(&problems, "- %s, %s, repetition %d: %s (%s)\n", p.truth.ID, arm, p.rep, r.Status, r.Problem)
				continue
			}
			scores[arm], have[arm] = compareAnswer(p.truth, a), r
		}
		if len(scores) < len(arms) {
			continue
		}
		pairs++
		fmt.Fprintf(&endpoints, "| %s | %d |", p.truth.ID, p.rep)
		for _, arm := range arms {
			s := scores[arm]
			totals[arm].add(have[arm], s)
			t := s.total()
			fmt.Fprintf(&endpoints, " %d / %d / %d |", t.Correct, t.Invented, t.Missed)
			if len(s.Invented) > 0 {
				fmt.Fprintf(&invented, "- %s, %s, repetition %d: %s\n", p.truth.ID, arm, p.rep, strings.Join(s.Invented, "; "))
			}
		}
		endpoints.WriteString("\n")
	}
	if fake {
		out.WriteString("**These runs used the fake agent. They are not results.**\n\n")
	}
	var names []string
	for m := range models {
		names = append(names, m)
	}
	slices.Sort(names)
	fmt.Fprintf(&out, "Model: %s. Complete pairs (both arms answered): %d of %d planned. Only they are counted below.\n\n",
		strings.Join(names, ", "), pairs, len(truths)*reps)
	if pairs < len(truths)*reps {
		out.WriteString("**The comparison is incomplete.**\n\n")
	}
	out.WriteString("| Category | Arm | Correct | Invented | Missed | Undecided |\n|---|---|---|---|---|---|\n")
	for _, c := range []struct {
		name string
		of   func(score) tally
	}{
		{"Fields", func(s score) tally { return s.Fields }},
		{"Status codes", func(s score) tally { return s.Statuses }},
		{"Types and rules", func(s score) tally { return s.Rules }},
		{"**All**", score.total},
	} {
		for _, arm := range arms {
			t := c.of(totals[arm].score)
			fmt.Fprintf(&out, "| %s | %s | %d | %d | %d | %d |\n", c.name, arm, t.Correct, t.Invented, t.Missed, t.Undecided)
		}
	}
	out.WriteString("\n| Arm | Invented share of decided claims | Found share of the truth | Mean estimated usage (USD) | Mean time (s) |\n|---|---|---|---|---|\n")
	for _, arm := range arms {
		a := totals[arm]
		t := a.score.total()
		fmt.Fprintf(&out, "| %s | %s | %s | %.3f | %.0f |\n", arm, share(t.Invented, t.Correct+t.Invented),
			share(t.Correct, t.Correct+t.Missed), a.cost/float64(max(1, a.runs)), a.seconds/float64(max(1, a.runs)))
	}
	out.WriteString("\nEstimated usage is what Claude Code prints. On a subscription it is not a charge.\n")
	fmt.Fprintf(&out, "Runs of the apiwitness arm that called no ApiWitness tool: %d.\n", unused)
	if changed > 0 {
		fmt.Fprintf(&out, "\n**%d runs were made with a truth file that has changed since. The reason must be recorded above.**\n", changed)
	}
	if pairs > 0 {
		out.WriteString("\n### By endpoint (correct / invented / missed)\n\n| Endpoint | Repetition | alone | apiwitness |\n|---|---|---|---|\n")
		out.WriteString(endpoints.String())
	}
	if invented.Len() > 0 {
		out.WriteString("\n### Every claim counted as invented\n\n" + invented.String())
	}
	if problems.Len() > 0 {
		out.WriteString("\n### Runs that were not counted\n\n" + problems.String())
	}
	out.WriteString("\n")
	return out.String()
}

func share(part, whole int) string {
	if whole == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f %%", 100*float64(part)/float64(whole))
}

func usedServer(r record) bool {
	for name, n := range r.Tools {
		if strings.HasPrefix(name, serverPrefix) && n > 0 {
			return true
		}
	}
	return false
}
