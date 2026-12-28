package knowledge

// Origin is how a fact was established. It is an output only: the single way
// to obtain one is Fact.Origin, and nothing accepts it as input.
type Origin string

// The origins, in the order of precedence.
const (
	OriginDeclared      Origin = "declared"
	OriginDerived       Origin = "derived"
	OriginFrameworkRule Origin = "framework_rule"
	OriginAgentTraced   Origin = "agent_traced"
	OriginHypothesis    Origin = "hypothesis"
)

// Label is the text a user sees beside a fact or an assertion.
type Label string

// The six labels. LabelUserLimit marks a limit chosen by a person, such as a
// maximum duration, and is never the label of a fact.
const (
	LabelDeclared      Label = "Declared"
	LabelDerived       Label = "Derived"
	LabelFrameworkRule Label = "Framework rule"
	LabelAgentTraced   Label = "Traced by agent"
	LabelNeedsReview   Label = "Needs review"
	LabelUserLimit     Label = "User limit"
)

// Origin computes the origin from the evidence records. When several apply,
// the first of declared, derived, framework_rule and agent_traced wins:
//
//   - one source record, or any contract record: declared;
//   - two or more source records: derived;
//   - a rule whose version was detected, or that holds for every version:
//     framework_rule;
//   - a trace: agent_traced;
//   - otherwise: hypothesis.
//
// A record whose payload is missing counts for nothing.
func (f Fact) Origin() Origin {
	var sources, contracts, rules, traces int
	for _, e := range f.Evidence {
		switch {
		case e.Type == EvidenceSource && e.Source != nil:
			sources++
		case e.Type == EvidenceContract && e.Contract != nil:
			contracts++
		case e.Type == EvidenceRule && e.Rule != nil:
			if e.Rule.DetectedVersion != "" || e.Rule.VersionRange == "" {
				rules++
			}
		case e.Type == EvidenceTrace && e.Trace != nil:
			traces++
		}
	}
	switch {
	case sources == 1 || contracts > 0:
		return OriginDeclared
	case sources > 1:
		return OriginDerived
	case rules > 0:
		return OriginFrameworkRule
	case traces > 0:
		return OriginAgentTraced
	default:
		return OriginHypothesis
	}
}

// Label returns the text for the fact's origin.
func (f Fact) Label() Label {
	switch f.Origin() {
	case OriginDeclared:
		return LabelDeclared
	case OriginDerived:
		return LabelDerived
	case OriginFrameworkRule:
		return LabelFrameworkRule
	case OriginAgentTraced:
		return LabelAgentTraced
	default:
		return LabelNeedsReview
	}
}
