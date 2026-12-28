package investigate

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// The checks a failure names: the requirements of spec 04.
const (
	CheckSchema  = "IN-1"
	CheckFile    = "IN-2"
	CheckQuote   = "IN-3"
	CheckChain   = "IN-4"
	CheckSymbols = "IN-5"
	CheckStatus  = "IN-6"
)

// maxCitedLines bounds one citation, so that a target cannot appear only
// somewhere in a large excerpt.
const maxCitedLines = 40

// Failure is one check a trace did not pass.
type Failure struct {
	Check   string `json:"check"`
	Step    int    `json:"step,omitempty"` // from 1; 0 for the whole trace
	Message string `json:"message"`
}

// Result is the verdict on a trace. Fact and Evidence are set only when it is
// accepted; Attribute names the agent in them.
type Result struct {
	Accepted bool               `json:"accepted"`
	Failures []Failure          `json:"failures,omitempty"`
	Fact     knowledge.Fact     `json:"fact,omitzero"`
	Evidence knowledge.Evidence `json:"evidence,omitzero"`
}

type checker struct {
	p        *codebase
	failures []Failure
}

func (c *checker) fail(check string, step int, format string, args ...any) {
	c.failures = append(c.failures, Failure{Check: check, Step: step, Message: fmt.Sprintf(format, args...)})
}

// Check verifies a trace against the gap it explains and the sources (IN-1 to
// IN-6). Whatever it cannot verify it rejects.
func Check(trace Trace, gap knowledge.Gap, index SourceIndex) Result {
	c := &checker{}
	document, err := json.Marshal(trace)
	if err == nil {
		err = checkShape(document)
	}
	if err != nil {
		c.fail(CheckSchema, 0, "%s", short(err.Error()))
		return Result{Failures: c.failures}
	}
	c.p = newCodebase(index)
	c.belongs(trace, gap)

	links := make([]*link, len(trace.Steps))
	var previous target
	for i, step := range trace.Steps {
		n := i + 1
		l := &link{step: step}
		links[i] = l
		cited := c.cite(l, n)
		var errFrom, errTo error
		l.from, errFrom = c.p.lookup(step.From)
		l.to, errTo = c.p.lookup(step.To)
		// A file that is not read explains a missing symbol: report the file.
		if cited && errFrom != nil {
			c.fail(CheckSymbols, n, "from: %v", errFrom)
		}
		if cited && errTo != nil {
			c.fail(CheckSymbols, n, "to: %v", errTo)
		}
		if errFrom == nil && i > 0 && previous.qualified != "" && !l.from.same(previous) {
			c.fail(CheckChain, n, "the step starts at %q, but the one before ended at %q; set from to that, or "+
				"add the missing step between them",
				short(step.From), short(trace.Steps[i-1].To))
		}
		previous = l.to
		if !cited || errFrom != nil || errTo != nil {
			continue
		}
		if err := c.p.verify(l, links[:i]); err != nil {
			c.fail(CheckSymbols, n, "%v", err)
		}
	}
	if len(c.failures) == 0 {
		c.conclusion(trace, links)
	} else {
		c.stated(trace, links[len(links)-1])
	}
	if len(c.failures) > 0 {
		return Result{Failures: c.failures}
	}
	return c.result(trace, links)
}

// belongs checks that the trace is about this gap and starts at its symbol.
func (c *checker) belongs(trace Trace, gap knowledge.Gap) {
	if trace.GapID != gap.ID {
		c.fail(CheckChain, 0, "the trace names gap %q; set gap_id to %q", short(trace.GapID), gap.ID)
	}
	c.operation(trace.Conclusion, gap)
	want, err := c.p.lookup(gap.Symbol)
	if err != nil {
		c.fail(CheckChain, 1, "the symbol of the gap cannot be found, so this gap cannot be traced: %v", err)
		return
	}
	if got, err := c.p.lookup(trace.Steps[0].From); err == nil && !got.same(want) {
		c.fail(CheckChain, 1, "set from of step 1 to the symbol of the gap, %q", gap.Symbol)
	}
}

// operation checks that the conclusion is about an operation the gap names: its
// own or, for a gap shared by several, one it blocks. A call belongs to no
// operation, so it may name none when the gap has none of its own.
func (c *checker) operation(k Conclusion, gap knowledge.Gap) {
	if k.Operation == "" && gap.Operation == "" && k.Kind == string(knowledge.KindCall) {
		return
	}
	named := k.Operation != "" && (k.Operation == gap.Operation || slices.Contains(gap.Blocks, k.Operation))
	if !named {
		operations := slices.Clone(gap.Blocks)
		if gap.Operation != "" && !slices.Contains(operations, gap.Operation) {
			operations = append(operations, gap.Operation)
		}
		c.fail(CheckChain, 0, "set conclusion.operation to an operation of the gap: %s",
			strings.Join(operations, ", "))
	}
}

// cite checks the file and the quote of a step (IN-2, IN-3).
func (c *checker) cite(l *link, step int) bool {
	cite := l.step.Cite
	f, ok := c.p.index.File(cite.Path)
	if !ok {
		reason := "is not a file of the project; use a path as the read tools give it"
		skipped := false
		for _, s := range c.p.index.Skipped() {
			if cite.Path == s.Path || len(cite.Path) > len(s.Path) && cite.Path[:len(s.Path)+1] == s.Path+"/" {
				reason, skipped = "was not read: "+string(s.Reason), true
			}
		}
		if skipped {
			reason += "; what is in it cannot be cited"
		}
		c.fail(CheckFile, step, "%q %s", short(cite.Path), reason)
		return false
	}
	if testSource.MatchString(cite.Path) || f.Tree == nil {
		c.fail(CheckFile, step, "%q is not a source file of the product; cite the code that runs", short(cite.Path))
		return false
	}
	start, end := cite.Lines[0], cite.Lines[1]
	if _, ok := c.p.index.Snippet(cite.Path, start, end); !ok {
		c.fail(CheckQuote, step, "%q has no lines %d-%d; get_source gives total_lines", short(cite.Path), start, end)
		return false
	}
	if end-start >= maxCitedLines {
		c.fail(CheckQuote, step, "cite at most %d lines: narrow the range to the quoted code", maxCitedLines)
		return false
	}
	text, _ := c.p.index.TextFile(cite.Path)
	lines := lineSpan(text, start, end)
	quote, ok := find(lex(text[lines.start:lines.end], lines.start), lex(cite.Quote, 0))
	if !ok {
		c.fail(CheckQuote, step, "the quote is not in lines %d-%d; copy it exactly, or widen lines to those that "+
			"hold it", start, end)
		return false
	}
	l.file, l.quote = f, quote
	for _, bad := range f.Tree.Errors() {
		if bad.StartByte < quote.end && quote.start < bad.EndByte {
			c.fail(CheckQuote, step, "the quoted lines could not be parsed, so this code cannot be cited")
			return false
		}
	}
	if !telling(f, quote) {
		c.fail(CheckQuote, step, "the quote shows no code to check; quote more than braces, comments, text or imports")
		return false
	}
	return true
}

// stated reports a status missing from the last citation even when the steps
// failed, so that one correction can fix both.
func (c *checker) stated(trace Trace, last *link) {
	status := trace.Conclusion.Status
	if status != 0 && last.file != nil && !slices.Contains(codes(statuses(last.file, last.quote)), status) {
		c.fail(CheckStatus, len(trace.Steps), "status %d is not in the quoted code of the last step; quote the line "+
			"that states it, as a number or a constant such as HttpStatus.CONFLICT", status)
	}
}
