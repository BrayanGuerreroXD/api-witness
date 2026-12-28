package contract

import (
	"maps"
	"slices"
	"strconv"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// ruleSet is the constraints both sides put on one value, with the facts that
// describe the value itself.
type ruleSet struct {
	code, contract           []knowledge.Fact
	codeValue, contractValue knowledge.Fact
	operation, subject       string
}

// The rules that a contract states otherwise: presence as "required" or as a
// minimum length, and lengths as one size rule.
const (
	ruleNotNull  = "not_null"
	ruleNotBlank = "not_blank"
	ruleNotEmpty = "not_empty"
	ruleSize     = "size"
)

// family makes the two spellings of a numeric bound one rule.
func family(rule string) string {
	switch rule {
	case "decimal_min":
		return "min"
	case "decimal_max":
		return "max"
	}
	return rule
}

// comparableArgs drops what only spells a default.
func comparableArgs(args map[string]string) map[string]string {
	out := maps.Clone(args)
	if out["inclusive"] == "true" {
		delete(out, "inclusive")
	}
	return out
}

func (c *comparison) rules(set ruleSet) {
	declared := map[string]knowledge.Fact{}
	for _, f := range set.contract {
		f.Value.Args = maps.Clone(f.Value.Args)
		declared[family(f.Value.Rule)] = f
	}
	has := func(rule string) bool {
		return slices.ContainsFunc(set.code, func(f knowledge.Fact) bool { return f.Value.Rule == rule })
	}
	used := map[string]bool{}

	// "not blank" and "not empty" are a minimum length of one.
	size, sized := declared[ruleSize]
	minimum, _ := strconv.Atoi(size.Value.Args["min"])
	filled := sized && minimum >= 1
	whole := size
	whole.Value.Args = maps.Clone(size.Value.Args)
	if filled && minimum == 1 && (has(ruleNotBlank) || has(ruleNotEmpty)) &&
		!slices.ContainsFunc(set.code, func(f knowledge.Fact) bool {
			return f.Value.Rule == ruleSize && f.Value.Args["min"] != ""
		}) {
		delete(size.Value.Args, "min")
		declared[ruleSize] = size
		if len(size.Value.Args) == 0 {
			delete(declared, ruleSize)
		}
	}
	required := set.contractValue.Value.Required != nil && *set.contractValue.Value.Required &&
		(set.contractValue.Value.Nullable == nil || !*set.contractValue.Value.Nullable)

	for _, code := range set.code {
		rule := family(code.Value.Rule)
		switch {
		case rule == ruleNotNull && required:
			c.report.Matched = append(c.report.Matched, Match{Code: code, Contract: set.contractValue})
			continue
		case (rule == ruleNotBlank || rule == ruleNotEmpty) && filled:
			c.report.Matched = append(c.report.Matched, Match{Code: code, Contract: realign(whole, set.operation, set.subject)})
			continue
		}
		if bound, other, same := signMatch(rule, set.codeValue.Value.Type, declared); same {
			used[bound] = true
			c.report.Matched = append(c.report.Matched, Match{Code: code, Contract: realign(other, set.operation, set.subject)})
			continue
		}
		other, ok := declared[rule]
		if !ok {
			c.onlyCode(code)
			continue
		}
		used[rule] = true
		aligned := other
		aligned.Value.Rule = code.Value.Rule
		aligned = realign(aligned, set.operation, set.subject)
		left, right := code, aligned
		left.Value.Args, right.Value.Args = comparableArgs(code.Value.Args), comparableArgs(aligned.Value.Args)
		if knowledge.Differ(left, right) {
			c.pair(code, aligned)
			continue
		}
		c.report.Matched = append(c.report.Matched, Match{Code: code, Contract: aligned})
	}
	for _, rule := range slices.Sorted(maps.Keys(declared)) {
		if !used[rule] {
			c.onlyContract(realign(declared[rule], set.operation, set.subject))
		}
	}
}

// signRules are the code rules that a contract states as a bound at zero.
var signRules = map[string]struct {
	bound   string // "min" or "max"
	open    bool   // whether zero itself is excluded
	integer string // the closed bound that says the same of an integer
}{
	"positive":         {bound: "min", open: true, integer: "1"},
	"positive_or_zero": {bound: "min"},
	"negative":         {bound: "max", open: true, integer: "-1"},
	"negative_or_zero": {bound: "max"},
}

// signMatch returns the contract bound that says what a sign rule says.
func signMatch(rule, typ string, declared map[string]knowledge.Fact) (string, knowledge.Fact, bool) {
	sign, ok := signRules[rule]
	if !ok {
		return "", knowledge.Fact{}, false
	}
	other, ok := declared[sign.bound]
	if !ok {
		return "", knowledge.Fact{}, false
	}
	args := comparableArgs(other.Value.Args)
	open := args["inclusive"] == "false"
	same := args["value"] == "0" && open == sign.open ||
		typ == "integer" && sign.integer != "" && args["value"] == sign.integer && !open
	return sign.bound, other, same
}
