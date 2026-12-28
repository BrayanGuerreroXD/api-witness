package investigate

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// result builds the fact an accepted trace concludes, with its trace evidence.
func (c *checker) result(trace Trace, gap knowledge.Gap, links []*link) Result {
	proof := &knowledge.TraceRef{Assumptions: slices.Clone(trace.Assumptions)}
	for _, l := range links {
		lines := l.step.Cite.Lines
		snippet, _ := c.p.index.Snippet(l.file.Path, lines[0], lines[1])
		proof.Citations = append(proof.Citations, knowledge.SourceRef{
			Path: l.file.Path, StartLine: lines[0], EndLine: lines[1],
			Symbol: l.within.Qualified, Hash: knowledge.HashSnippet(snippet),
		})
	}
	k := trace.Conclusion
	kind := knowledge.FactKind(k.Kind)
	operation, subject := gap.Operation, ""
	var value knowledge.Value
	last := links[len(links)-1]
	switch kind {
	case knowledge.KindOutcome:
		value.Condition, value.Status = knowledge.Condition(k.Condition), k.Status
		if symbol, ok := value.Condition.ExceptionSymbol(); ok {
			t, _ := c.p.lookup(symbol)
			value.Condition = knowledge.ExceptionCondition(symbolName(t))
		}
	case knowledge.KindResponseSchema:
		value.Condition, value.Schema = knowledge.ConditionSuccess, symbolName(last.to)
	case knowledge.KindCall:
		operation, subject = "", symbolName(links[0].from)
		value.From, value.To = subject, symbolName(last.to)
	}
	evidence := knowledge.Evidence{Type: knowledge.EvidenceTrace, Trace: proof}
	fact := knowledge.Fact{
		ID:   knowledge.FactID(kind, operation, subject, value),
		Kind: kind, Operation: operation, Subject: subject, Value: value,
		Evidence: []knowledge.Evidence{evidence},
	}
	return Result{Accepted: true, Fact: fact, Evidence: evidence}
}

// Attribute names the trace, the agent and the model in an accepted result,
// whose fact is then complete and valid.
func Attribute(r Result, traceID, agent, model string) (knowledge.Fact, error) {
	if !r.Accepted || r.Evidence.Trace == nil {
		return knowledge.Fact{}, errors.New("attribute trace: the trace was not accepted")
	}
	if strings.TrimSpace(traceID) == "" || strings.TrimSpace(agent) == "" || strings.TrimSpace(model) == "" {
		return knowledge.Fact{}, errors.New("attribute trace: the trace id, agent and model are required")
	}
	proof := *r.Evidence.Trace
	proof.ID, proof.Agent, proof.Model = traceID, agent, model
	fact := r.Fact
	fact.Evidence = []knowledge.Evidence{{Type: knowledge.EvidenceTrace, Trace: &proof}}
	if err := fact.Validate(); err != nil {
		return knowledge.Fact{}, fmt.Errorf("attribute trace: %w", err)
	}
	return fact, nil
}
