package contract

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// Declared returns the facts of the operations that a contract states and the
// code facts do not, with the schemas they use. It serves contract-first
// projects, where those operations have no code of their own to read. The facts
// get the ids the reader would give them; a schema whose name the code already
// uses is renamed, so that the two are never mixed.
func Declared(c *Contract, code []knowledge.Fact) []knowledge.Fact {
	known := map[string]bool{}
	taken := map[string]bool{}
	for _, f := range code {
		switch f.Kind {
		case knowledge.KindOperation:
			known[operationKey(f)] = true
		case knowledge.KindSchemaField:
			taken[schemaOfSubject(f)] = true
		}
	}
	wanted := map[string]bool{}
	for _, f := range c.Facts {
		if f.Kind == knowledge.KindOperation && !known[operationKey(f)] {
			wanted[operationID(f)] = true
		}
	}
	if len(wanted) == 0 {
		return nil
	}

	var out []knowledge.Fact
	fields := map[string][]knowledge.Fact{}
	rules := map[string][]knowledge.Fact{} // of schema fields, by subject
	for _, f := range c.Facts {
		switch {
		case wanted[operationID(f)]:
			out = append(out, f)
		case f.Operation == "" && f.Kind == knowledge.KindSchemaField:
			fields[schemaOfSubject(f)] = append(fields[schemaOfSubject(f)], f)
		case f.Operation == "" && f.Kind == knowledge.KindConstraint:
			rules[f.Subject] = append(rules[f.Subject], f)
		}
	}
	seen := map[string]bool{}
	for i := 0; i < len(out); i++ { // out grows while schemas are followed
		name := referenced(out[i].Value.Type)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		for _, field := range fields[name] {
			out = append(append(out, field), rules[field.Subject]...)
		}
	}
	for i := range out {
		out[i] = adopt(out[i], taken)
	}
	return out
}

func schemaOfSubject(f knowledge.Fact) string {
	return strings.TrimSuffix(f.Subject, "."+f.Value.Name)
}

// referenced returns the schema a type refers to, through arrays and maps.
func referenced(typ string) string {
	t, err := knowledge.ParseType(typ)
	if err != nil {
		return ""
	}
	for t.Elem != nil {
		t = *t.Elem
	}
	return t.Ref
}

// declaredMark renames a schema of the contract whose name the code also uses.
const declaredMark = "@contract"

// adopt gives a contract fact the names and the id of an analysis fact.
func adopt(f knowledge.Fact, taken map[string]bool) knowledge.Fact {
	rename := func(typ string) string {
		name := referenced(typ)
		if name == "" || !taken[name] {
			return typ
		}
		return strings.Replace(typ, knowledge.TypeRef+":"+name, knowledge.TypeRef+":"+name+declaredMark, 1)
	}
	f.Value.Type = rename(f.Value.Type)
	if taken[f.Value.Schema] {
		f.Value.Schema += declaredMark
	}
	// Longest first, so that "Page.items" wins over a schema named "Page".
	var owner string
	for name := range taken {
		if len(name) > len(owner) && f.Operation == "" && strings.HasPrefix(f.Subject, name+".") &&
			!strings.Contains(f.Subject[len(name)+1:], ".") {
			owner = name
		}
	}
	if owner != "" {
		f.Subject = owner + declaredMark + f.Subject[len(owner):]
	}
	f.Conflicts = slices.Clone(f.Conflicts)
	f.ID = knowledge.FactID(f.Kind, f.Operation, f.Subject, f.Value)
	return f
}

// fromContract reports whether a fact rests on a contract.
func fromContract(f knowledge.Fact) bool {
	return slices.ContainsFunc(f.Evidence, func(e knowledge.Evidence) bool { return e.Type == knowledge.EvidenceContract })
}
