package scenario

import (
	"fmt"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

func (v *validator) assertions() {
	for i, a := range v.step.Assert {
		path := fmt.Sprintf("%s.assert[%d]", v.path, i)
		v.references(a.In, path)
		v.references(a.Equals, path)
		if a.Body != "" {
			if _, err := ParsePath(a.Body); err != nil {
				v.fail(CodeInvalidPath, path+".body", "%v", err)
			}
		}
		if a.Type != "" && !validAssertedType(a.Type) {
			v.fail(CodeUnknownType, path+".type", "%q is not a type; use a neutral type such as string or array<integer>", a.Type)
		}
		label := v.label(a, path)
		v.report.Labels = append(v.report.Labels,
			AssertionLabel{StepID: v.step.ID, Index: i, Label: label, Evidence: a.Evidence})
	}
}

// label checks the citation of an assertion and computes its label. A backed
// assertion takes the origin of its fact (SC-14).
func (v *validator) label(a Assertion, path string) knowledge.Label {
	if a.MaxMS != nil && a.Evidence == "" {
		return knowledge.LabelUserLimit
	}
	if a.Evidence == "" {
		if f, ok := v.suggest(a); ok {
			v.add(Issue{Severity: SeverityWarning, Code: CodeUnbacked, Path: path, Suggestion: f.ID,
				Message: "the assertion cites no evidence; " + f.ID + " supports it"})
		}
		return knowledge.LabelNeedsReview
	}
	f, ok := v.facts.Fact(a.Evidence)
	if !ok {
		v.fail(CodeUnknownFact, path+".evidence", "no fact has the id %q", a.Evidence)
		return knowledge.LabelNeedsReview
	}
	if why := v.mismatch(a, f); why != "" {
		v.fail(CodeMismatch, path+".evidence", "%s does not support this assertion: %s", f.ID, why)
		return knowledge.LabelNeedsReview
	}
	return f.Label()
}

// mismatch says why a fact does not support an assertion, or returns "".
func (v *validator) mismatch(a Assertion, f knowledge.Fact) string {
	switch {
	case a.Status != nil:
		return v.statusMismatch(*a.Status, f)
	case a.MaxMS != nil:
		return "max_ms is a limit you choose, not a claim about the code, so it takes no evidence"
	case a.Header != "":
		return "no kind of fact backs a header assertion; remove the evidence and it is labelled Needs review"
	case a.HasEquals || a.Equals != nil:
		return "no kind of fact backs equals; remove the evidence and it is labelled Needs review"
	case a.In != nil:
		return v.enumMismatch(a, f)
	default:
		return v.fieldMismatch(a, f)
	}
}

func (v *validator) statusMismatch(status int, f knowledge.Fact) string {
	need := fmt.Sprintf("status %d needs an outcome fact of %s under condition %s with status %d",
		status, v.step.Operation, v.condition, status)
	switch {
	case f.Kind != knowledge.KindOutcome:
		return need + ", not a fact of kind " + string(f.Kind)
	case f.Operation != v.step.Operation || f.Value.Condition != v.condition || f.Value.Status != status:
		return fmt.Sprintf("%s, not one of %s under condition %s with status %d",
			need, f.Operation, f.Value.Condition, f.Value.Status)
	}
	return ""
}

// responses returns the response_schema facts of the step.
func (v *validator) responses() []knowledge.Fact {
	return slices.DeleteFunc(slices.Clone(v.facts.OperationFacts(v.step.Operation)), func(f knowledge.Fact) bool {
		return f.Kind != knowledge.KindResponseSchema || f.Value.Condition != v.condition
	})
}

// at finds what a response schema says about the asserted path.
func (v *validator) at(a Assertion, response knowledge.Fact) (shape, bool) {
	segments, err := ParsePath(a.Body)
	if err != nil {
		return shape{}, false
	}
	at, found, _ := walk(v.facts, valueType(response.Value), segments)
	return at, found
}

// claim says why what is known about a place contradicts exists or type.
func claim(a Assertion, at shape) string {
	switch {
	case a.Exists != nil && !*a.Exists:
		return "a fact about the response can only back exists: true"
	case a.Type != "" && !sameType(a.Type, at.typ):
		return fmt.Sprintf("%s has type %q, not %q", a.Body, at.typ, a.Type)
	}
	return ""
}

// sameType accepts the exact type, or "array", "map" or "object" for a type
// of that family.
func sameType(asserted, actual string) bool {
	switch asserted {
	case actual:
		return actual != ""
	case knowledge.TypeArray, knowledge.TypeMap:
		return strings.HasPrefix(actual, asserted+"<")
	case "object":
		return strings.HasPrefix(actual, knowledge.TypeRef+":") || strings.HasPrefix(actual, knowledge.TypeMap+"<")
	}
	return false
}

func (v *validator) fieldMismatch(a Assertion, f knowledge.Fact) string {
	need := fmt.Sprintf("body %s needs a response_schema or schema_field fact of %s under condition %s",
		a.Body, v.step.Operation, v.condition)
	switch f.Kind {
	case knowledge.KindResponseSchema:
		if f.Operation != v.step.Operation || f.Value.Condition != v.condition {
			return need
		}
		at, found := v.at(a, f)
		if !found {
			return fmt.Sprintf("the response schema has no %s", a.Body)
		}
		return claim(a, at)
	case knowledge.KindSchemaField:
		for _, response := range v.responses() {
			if at, found := v.at(a, response); found && at.field != nil && at.field.ID == f.ID {
				return claim(a, at)
			}
		}
		return need + "; this field is not at that path of the response"
	}
	return need + ", not a fact of kind " + string(f.Kind)
}

// enumMismatch checks an in assertion against an enum constraint of the field
// at its path: both must list the same values.
func (v *validator) enumMismatch(a Assertion, f knowledge.Fact) string {
	need := fmt.Sprintf("in needs a constraint fact of kind enum for the field at %s of the response", a.Body)
	if f.Kind != knowledge.KindConstraint || f.Value.Rule != "enum" {
		return need + ", not a fact of kind " + string(f.Kind)
	}
	for _, response := range v.responses() {
		at, found := v.at(a, response)
		if !found || at.field == nil || at.field.Subject != f.Subject {
			continue
		}
		asserted := map[string]bool{}
		for _, value := range a.In {
			asserted[valueText(value)] = true
		}
		same := len(asserted) == len(f.Value.Enum)
		for _, value := range f.Value.Enum {
			same = same && asserted[value]
		}
		if !same {
			return "the allowed values are " + strings.Join(f.Value.Enum, ", ")
		}
		return claim(a, at)
	}
	return need
}

// suggest finds a fact that would support an assertion without evidence.
func (v *validator) suggest(a Assertion) (knowledge.Fact, bool) {
	var candidates []knowledge.Fact
	switch {
	case a.Status != nil:
		id := knowledge.FactID(knowledge.KindOutcome, v.step.Operation, "",
			knowledge.Value{Condition: v.condition, Status: *a.Status})
		if f, ok := v.facts.Fact(id); ok {
			candidates = append(candidates, f)
		}
		candidates = append(candidates, v.facts.OperationFacts(v.step.Operation)...)
	case a.Body != "" && !a.HasEquals && a.Equals == nil:
		for _, response := range v.responses() {
			at, found := v.at(a, response)
			switch {
			case found && a.In != nil && at.field != nil:
				owner := at.field.Subject[:max(0, strings.LastIndex(at.field.Subject, "."))]
				candidates = append(candidates, v.facts.SchemaFacts(owner)...)
			case found && at.field != nil:
				candidates = append(candidates, *at.field)
			}
			candidates = append(candidates, response)
		}
	}
	for _, f := range candidates {
		if v.mismatch(a, f) == "" {
			return f, true
		}
	}
	return knowledge.Fact{}, false
}
