package contract

import (
	"cmp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// Entry is a statement that only one side makes.
type Entry struct {
	Fact knowledge.Fact  `json:"fact"`
	Gaps []knowledge.Gap `json:"gaps,omitempty"`
}

// Difference is one subject that the two sides describe differently. Each fact
// keeps its own evidence, so both locations are known.
type Difference struct {
	Code     knowledge.Fact  `json:"code"`
	Contract knowledge.Fact  `json:"contract"`
	Fields   []string        `json:"fields"` // the parts of the value that differ
	Gaps     []knowledge.Gap `json:"gaps,omitempty"`
}

// Match is a code fact and the contract fact that agrees with it.
type Match struct {
	Code     knowledge.Fact `json:"code"`
	Contract knowledge.Fact `json:"contract"`
}

// Report groups the result of a comparison.
type Report struct {
	OnlyInCode     []Entry      `json:"only_in_code"`
	OnlyInContract []Entry      `json:"only_in_contract"`
	Different      []Difference `json:"different"`
	Matched        []Match      `json:"matched"`
	// Operations counts the operations; the lists above hold facts.
	Operations OperationCounts `json:"operations"`
	// Hint is set when few operations match and most would under another
	// base path. Nothing is changed by it.
	Hint *BasePathHint `json:"base_path_hint,omitempty"`
	// Gaps are those that name no operation, which may explain any of the
	// statements only the contract makes.
	Gaps []knowledge.Gap `json:"gaps,omitempty"`
}

// Compare compares what the code says with what a contract says. It changes
// neither slice. Operations are matched by method and normalised path, and
// schemas through the operations that use them. In the report, contract facts
// use the names of the code: operation, parameter and schema. Code facts that
// a contract declared are not part of what the code says. A gap that names no
// place in the comparison is listed once, in the report.
func Compare(code, contract []knowledge.Fact, gaps []knowledge.Gap) Report {
	c := &comparison{code: index(slices.DeleteFunc(slices.Clone(code), fromContract)), contract: index(contract),
		gaps: gaps, listed: map[string]bool{}}
	c.operations()
	c.schemas()
	c.auth()
	r := c.sorted()
	r.Gaps = loose(gaps, r)
	r.Operations = c.count(r)
	r.Hint = c.hint(r.Operations.Both)
	return r
}

type comparison struct {
	code, contract facts
	gaps           []knowledge.Gap
	report         Report
	queue          []schemaPair
	listed         map[string]bool
	shared         []operationPair // the operations of both sides
}

// operationPair names one operation as each side does.
type operationPair struct{ code, contract string }

// facts is one side, indexed for matching.
type facts struct {
	operations []knowledge.Fact
	byOp       map[string][]knowledge.Fact // parameters, outcomes, responses
	fields     map[string][]knowledge.Fact // by schema name
	rules      map[string][]knowledge.Fact // by operation and subject
	auths      []knowledge.Fact
}

func index(all []knowledge.Fact) facts {
	f := facts{byOp: map[string][]knowledge.Fact{}, fields: map[string][]knowledge.Fact{},
		rules: map[string][]knowledge.Fact{}}
	for _, fact := range all {
		switch fact.Kind {
		case knowledge.KindOperation:
			f.operations = append(f.operations, fact)
		case knowledge.KindParameter, knowledge.KindOutcome, knowledge.KindResponseSchema:
			f.byOp[fact.Operation] = append(f.byOp[fact.Operation], fact)
		case knowledge.KindSchemaField:
			schema := strings.TrimSuffix(fact.Subject, "."+fact.Value.Name)
			f.fields[schema] = append(f.fields[schema], fact)
		case knowledge.KindConstraint:
			key := ruleKey(fact.Operation, fact.Subject)
			f.rules[key] = append(f.rules[key], fact)
		case knowledge.KindAuth:
			f.auths = append(f.auths, fact)
		}
	}
	return f
}

func ruleKey(operation, subject string) string { return operation + "\x00" + subject }

// auth compares the security of the application, which code readers do not
// attach to routes, with what the contract requires of the operations both
// sides have. An operation of one side only is counted once, as an operation.
func (c *comparison) auth() {
	declared := map[string]knowledge.Fact{}
	for _, f := range c.contract.auths {
		declared[f.Operation] = f
	}
	required := false
	for _, pair := range c.shared {
		f, ok := declared[pair.contract]
		if !ok {
			continue
		}
		required = true
		f = realign(f, pair.code, f.Subject)
		if len(c.code.auths) == 0 {
			c.onlyContract(f)
			continue
		}
		c.report.Matched = append(c.report.Matched, Match{Code: c.code.auths[0], Contract: f})
	}
	if !required && len(c.shared) > 0 {
		for _, f := range c.code.auths {
			c.onlyCode(f)
		}
	}
}

// realign renames a copy of a contract fact as the code names the subject.
func realign(f knowledge.Fact, operation, subject string) knowledge.Fact {
	f.Operation, f.Subject = operation, subject
	f.ID = knowledge.FactID(f.Kind, operation, subject, f.Value) + idSuffix
	f.Conflicts = slices.Clone(f.Conflicts)
	return f
}

func (c *comparison) onlyCode(f knowledge.Fact) {
	if !c.listed["code "+f.ID] {
		c.listed["code "+f.ID] = true
		c.report.OnlyInCode = append(c.report.OnlyInCode, Entry{Fact: f, Gaps: c.near(f)})
	}
}

func (c *comparison) onlyContract(f knowledge.Fact) {
	if !c.listed["contract "+f.ID] {
		c.listed["contract "+f.ID] = true
		c.report.OnlyInContract = append(c.report.OnlyInContract, Entry{Fact: f, Gaps: c.near(f)})
	}
}

func (c *comparison) sorted() Report {
	r := c.report
	slices.SortStableFunc(r.OnlyInCode, func(a, b Entry) int { return cmp.Compare(a.Fact.ID, b.Fact.ID) })
	slices.SortStableFunc(r.OnlyInContract, func(a, b Entry) int { return cmp.Compare(a.Fact.ID, b.Fact.ID) })
	slices.SortStableFunc(r.Different, func(a, b Difference) int {
		return cmp.Or(cmp.Compare(a.Code.ID, b.Code.ID), cmp.Compare(a.Contract.ID, b.Contract.ID))
	})
	slices.SortStableFunc(r.Matched, func(a, b Match) int {
		return cmp.Or(cmp.Compare(a.Code.ID, b.Code.ID), cmp.Compare(a.Contract.ID, b.Contract.ID))
	})
	return r
}
