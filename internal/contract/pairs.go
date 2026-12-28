package contract

import (
	"maps"
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// pair files two facts about one subject as matched or different, and links
// the conflicts of a difference in both directions.
func (c *comparison) pair(code, other knowledge.Fact) {
	if !knowledge.Differ(withoutEnum(code), withoutEnum(other)) {
		c.report.Matched = append(c.report.Matched, Match{Code: code, Contract: other})
		return
	}
	linked := []knowledge.Fact{code, other}
	linked[0].Conflicts = slices.Clone(code.Conflicts)
	linked[1].Conflicts = slices.Clone(other.Conflicts)
	// LinkConflicts keeps only the links between the facts it is given.
	knowledge.LinkConflicts(linked)
	code.Conflicts = union(code.Conflicts, linked[0].Conflicts)
	other.Conflicts = union(other.Conflicts, linked[1].Conflicts)
	c.report.Different = append(c.report.Different, Difference{
		Code: code, Contract: other, Fields: differing(withoutEnum(code).Value, withoutEnum(other).Value), Gaps: c.near(code, other),
	})
}

func union(a, b []string) []string {
	out := append(slices.Clone(a), b...)
	slices.Sort(out)
	return slices.Compact(out)
}

// differing names the parts of two values that both state and state otherwise.
func differing(a, b knowledge.Value) []string {
	var out []string
	add := func(name string, differs bool) {
		if differs {
			out = append(out, name)
		}
	}
	text := func(x, y string) bool { return x != "" && y != "" && x != y }
	flag := func(x, y *bool) bool { return x != nil && y != nil && *x != *y }
	add("status", a.Status != 0 && b.Status != 0 && a.Status != b.Status)
	add("type", text(a.Type, b.Type))
	add("schema", text(a.Schema, b.Schema))
	add("required", flag(a.Required, b.Required))
	add("nullable", flag(a.Nullable, b.Nullable))
	add("args", len(a.Args) > 0 && len(b.Args) > 0 && !maps.Equal(a.Args, b.Args))
	add("enum", len(a.Enum) > 0 && len(b.Enum) > 0 &&
		!slices.Equal(slices.Sorted(slices.Values(a.Enum)), slices.Sorted(slices.Values(b.Enum))))
	return out
}

// schemaPair is a code schema and the contract schema used in its place.
type schemaPair struct{ code, contract string }

// alignType renames the schemas of a contract type as the code names them, and
// queues each pair to be compared. A type that either side does not know is
// not a difference.
func (c *comparison) alignType(other *knowledge.Value, code knowledge.Value) {
	if other.Type == "" || code.Type == "" {
		return
	}
	a, errA := knowledge.ParseType(code.Type)
	b, errB := knowledge.ParseType(other.Type)
	if errA != nil || errB != nil {
		return
	}
	aligned := c.align(a, b)
	other.Type = aligned.String()
	other.Schema = ""
	if aligned.Kind == knowledge.TypeRef {
		other.Schema = aligned.Ref
	}
}

func (c *comparison) align(code, other knowledge.TypeExpr) knowledge.TypeExpr {
	vague := func(t knowledge.TypeExpr) bool { return t.Kind == "unknown" || t.Kind == "object" }
	switch {
	case vague(code) || vague(other):
		return code
	case code.Kind == knowledge.TypeRef && other.Kind == knowledge.TypeRef:
		c.queue = append(c.queue, schemaPair{code: code.Ref, contract: other.Ref})
		return code
	case code.Kind == other.Kind && code.Elem != nil && other.Elem != nil:
		elem := c.align(*code.Elem, *other.Elem)
		return knowledge.TypeExpr{Kind: code.Kind, Elem: &elem}
	}
	return other
}

// schemas compares every pair of schemas that the operations lead to.
func (c *comparison) schemas() {
	seen := map[schemaPair]bool{}
	for len(c.queue) > 0 {
		p := c.queue[0]
		c.queue = c.queue[1:]
		if seen[p] {
			continue
		}
		seen[p] = true
		c.schema(p)
	}
}

func (c *comparison) schema(p schemaPair) {
	declared := map[string]knowledge.Fact{}
	for _, f := range c.contract.fields[p.contract] {
		declared[f.Value.Name] = f
	}
	used := map[string]bool{}
	for _, code := range c.code.fields[p.code] {
		other, ok := declared[code.Value.Name]
		if !ok {
			c.onlyCode(code)
			for _, rule := range c.code.rules[ruleKey("", code.Subject)] {
				c.onlyCode(rule)
			}
			continue
		}
		used[code.Value.Name] = true
		aligned := realign(other, "", code.Subject)
		c.alignType(&aligned.Value, code.Value)
		c.pair(code, aligned)
		c.rules(ruleSet{
			code: c.code.rules[ruleKey("", code.Subject)], contract: c.contract.rules[ruleKey("", other.Subject)],
			codeValue: code, contractValue: aligned, subject: code.Subject,
		})
	}
	for _, name := range slices.Sorted(maps.Keys(declared)) {
		if !used[name] {
			c.onlyContract(realign(declared[name], "", p.code+"."+name))
		}
	}
}

// withoutEnum drops the values of a parameter or field: its enum constraint
// states the same, and one difference is reported once.
func withoutEnum(f knowledge.Fact) knowledge.Fact {
	if f.Kind == knowledge.KindParameter || f.Kind == knowledge.KindSchemaField {
		f.Value.Enum = nil
	}
	return f
}
