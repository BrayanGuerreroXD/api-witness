package contract

import (
	"maps"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// template returns the path with its parameter names removed, and the names.
func template(path string) (string, []string) {
	var names []string
	segments := strings.Split(strings.Trim(path, "/"), "/")
	for i, segment := range segments {
		if name, ok := strings.CutPrefix(segment, "{"); ok && strings.HasSuffix(name, "}") {
			name, _, _ = strings.Cut(strings.TrimSuffix(name, "}"), ":")
			names = append(names, strings.TrimPrefix(name, "*"))
			segments[i] = "{}"
		}
	}
	return "/" + strings.Join(segments, "/"), names
}

func operationKey(f knowledge.Fact) string {
	path, _ := template(f.Value.Path)
	return strings.ToUpper(f.Value.Method) + " " + path
}

func operationID(f knowledge.Fact) string {
	if f.Operation != "" {
		return f.Operation
	}
	return knowledge.OperationID(f.Value.Method, f.Value.Path)
}

func (c *comparison) operations() {
	declared := map[string]knowledge.Fact{}
	for _, f := range c.contract.operations {
		declared[operationKey(f)] = f
	}
	used := map[string]bool{}
	for _, code := range c.code.operations {
		key := operationKey(code)
		other, ok := declared[key]
		if !ok {
			c.onlyCode(code)
			continue
		}
		used[key] = true
		c.shared = append(c.shared, operationPair{code: operationID(code), contract: operationID(other)})
		c.operation(code, other)
	}
	for _, key := range slices.Sorted(maps.Keys(declared)) {
		if !used[key] {
			c.onlyContract(declared[key])
		}
	}
}

func (c *comparison) operation(code, other knowledge.Fact) {
	id, otherID := operationID(code), operationID(other)
	// Contract path parameters are known by their place in the path.
	_, codeNames := template(code.Value.Path)
	_, contractNames := template(other.Value.Path)
	rename := map[string]string{}
	for i, name := range contractNames {
		if i < len(codeNames) {
			rename[name] = codeNames[i]
		}
	}
	operation := realign(other, id, "")
	operation.Value.Method, operation.Value.Path = code.Value.Method, code.Value.Path
	c.report.Matched = append(c.report.Matched, Match{Code: code, Contract: operation})

	c.parameters(id, otherID, rename)
	c.outcomes(id, otherID)
	c.responses(id, otherID)
}

func parameterKey(f knowledge.Fact) string {
	switch f.Value.Location {
	case "body":
		return "body"
	case "header":
		return "header." + strings.ToLower(f.Value.Name)
	}
	return f.Value.Location + "." + f.Value.Name
}

func ofKind(all []knowledge.Fact, kind knowledge.FactKind) []knowledge.Fact {
	return slices.DeleteFunc(slices.Clone(all), func(f knowledge.Fact) bool { return f.Kind != kind })
}

func (c *comparison) parameters(id, otherID string, rename map[string]string) {
	declared := map[string]knowledge.Fact{}
	filed := map[string]string{} // the subject the contract files its rules under
	for _, f := range ofKind(c.contract.byOp[otherID], knowledge.KindParameter) {
		subject := f.Subject
		if name, ok := rename[f.Value.Name]; ok && f.Value.Location == "path" {
			f.Value.Name, subject = name, "path."+name
		}
		key := parameterKey(f)
		filed[key] = f.Subject
		declared[key] = realign(f, id, subject)
	}
	used := map[string]bool{}
	for _, code := range ofKind(c.code.byOp[id], knowledge.KindParameter) {
		key := parameterKey(code)
		other, ok := declared[key]
		if !ok {
			c.onlyCode(code)
			for _, rule := range c.code.rules[ruleKey(id, code.Subject)] {
				c.onlyCode(rule)
			}
			continue
		}
		used[key] = true
		aligned := realign(other, id, code.Subject)
		aligned.Value.Name = code.Value.Name
		c.alignType(&aligned.Value, code.Value)
		c.pair(code, aligned)
		c.rules(ruleSet{
			code: c.code.rules[ruleKey(id, code.Subject)], contract: c.contract.rules[ruleKey(otherID, filed[key])],
			codeValue: code, contractValue: aligned, operation: id, subject: code.Subject,
		})
	}
	for _, key := range slices.Sorted(maps.Keys(declared)) {
		if !used[key] {
			c.onlyContract(declared[key])
		}
	}
}

// outcomes matches by status first, so that a named exception and the
// condition of a status meet, then by condition.
func (c *comparison) outcomes(id, otherID string) {
	declared := ofKind(c.contract.byOp[otherID], knowledge.KindOutcome)
	used := make([]bool, len(declared))
	covered := map[int]bool{}
	find := func(same func(knowledge.Value) bool) int {
		for i, d := range declared {
			if !used[i] && same(d.Value) {
				return i
			}
		}
		return -1
	}
	align := func(code, other knowledge.Fact) knowledge.Fact {
		other.Value.Condition = code.Value.Condition
		return realign(other, id, "")
	}
	var rest []knowledge.Fact
	for _, f := range ofKind(c.code.byOp[id], knowledge.KindOutcome) {
		if i := find(func(v knowledge.Value) bool { return v.Status == f.Value.Status }); i >= 0 {
			used[i], covered[f.Value.Status] = true, true
			c.pair(f, align(f, declared[i]))
			continue
		}
		rest = append(rest, f)
	}
	for _, f := range rest {
		// A second way to a status that is matched, such as another exception.
		if covered[f.Value.Status] {
			i := slices.IndexFunc(declared, func(d knowledge.Fact) bool { return d.Value.Status == f.Value.Status })
			c.report.Matched = append(c.report.Matched, Match{Code: f, Contract: align(f, declared[i])})
			continue
		}
		if i := find(func(v knowledge.Value) bool { return v.Condition == f.Value.Condition }); i >= 0 {
			used[i] = true
			c.pair(f, align(f, declared[i]))
			continue
		}
		c.onlyCode(f)
	}
	for i, f := range declared {
		if !used[i] {
			c.onlyContract(realign(f, id, ""))
		}
	}
}

func (c *comparison) responses(id, otherID string) {
	code := ofKind(c.code.byOp[id], knowledge.KindResponseSchema)
	declared := ofKind(c.contract.byOp[otherID], knowledge.KindResponseSchema)
	switch {
	case len(code) == 0:
		for _, f := range declared {
			c.onlyContract(realign(f, id, ""))
		}
	case len(declared) == 0:
		for _, f := range code {
			c.onlyCode(f)
		}
	default:
		aligned := realign(declared[0], id, "")
		c.alignType(&aligned.Value, code[0].Value)
		c.pair(code[0], aligned)
		for _, f := range code[1:] {
			c.onlyCode(f)
		}
	}
}
