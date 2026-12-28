package contract

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

func TestSignRulesMatchBoundsAtZero(t *testing.T) {
	tests := []struct {
		name, rule, schema string
		matches            bool
	}{
		{"positive", "positive", "{type: number, exclusiveMinimum: 0}", true},
		{"positive 3.0 integer", "positive", "{type: integer, minimum: 1}", true},
		{"positive number at one", "positive", "{type: number, minimum: 1}", false},
		{"positive includes zero", "positive", "{type: integer, minimum: 0}", false},
		{"positive or zero", "positive_or_zero", "{type: integer, minimum: 0}", true},
		{"negative", "negative", "{type: integer, exclusiveMaximum: 0}", true},
		{"negative or zero", "negative_or_zero", "{type: integer, maximum: 0}", true},
		{"other bound", "negative", "{type: integer, maximum: 5}", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := write(t, map[string]string{"api.yaml": header +
				"paths:\n  /a:\n    get:\n      parameters:\n        - {name: q, in: query, schema: " + tt.schema + "}\n" +
				"      responses: {}\n"})
			c, err := LoadFile(context.Background(), filepath.Join(dir, "api.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			var code []knowledge.Fact
			for _, f := range c.Facts {
				if f.Kind != knowledge.KindConstraint {
					f.Evidence = nil
					code = append(code, f)
				}
			}
			code = append(code, knowledge.Fact{ID: "rule", Kind: knowledge.KindConstraint, Operation: "GET /a",
				Subject: "query.q", Value: knowledge.Value{Rule: tt.rule}})
			r := Compare(code, c.Facts, nil)
			only := slices.ContainsFunc(r.OnlyInCode, func(e Entry) bool { return e.Fact.ID == "rule" })
			if only == tt.matches && len(r.Different) == 0 {
				t.Errorf("matches = %v: only in code %v, only in contract %v", !only, r.OnlyInCode, r.OnlyInContract)
			}
			if tt.matches && (only || len(r.OnlyInContract) > 0 || len(r.Different) > 0) {
				t.Errorf("not matched: %+v %+v", r.OnlyInContract, r.Different)
			}
			if !tt.matches && !only && len(r.Different) == 0 {
				t.Error("matched a bound that says something else")
			}
		})
	}
}

func TestGapsWithoutOperationAreListedOnce(t *testing.T) {
	c := loadFixture(t, "matching.yaml")
	gaps := []knowledge.Gap{{ID: "g", Reason: knowledge.GapGeneratedCode, Symbol: "UsersController"}}
	r := Compare(nil, c.Facts, gaps)
	for _, e := range r.OnlyInContract {
		if len(e.Gaps) > 0 {
			t.Fatalf("%s carries the gap", e.Fact.ID)
		}
	}
	if len(r.Gaps) != 1 {
		t.Errorf("report gaps = %v", r.Gaps)
	}
}

func TestDeclaredKeepsSchemasOfCodeApart(t *testing.T) {
	c := loadFixture(t, "matching.yaml")
	code := []knowledge.Fact{{ID: "f", Kind: knowledge.KindSchemaField, Subject: "User.id",
		Value: knowledge.Value{Name: "id"}}}
	facts := Declared(c, code)
	var names []string
	for _, f := range facts {
		if err := f.Validate(); err != nil {
			t.Error(err)
		}
		if strings.HasSuffix(f.ID, idSuffix) && f.Kind != knowledge.KindSchemaField && f.Kind != knowledge.KindConstraint {
			t.Errorf("id %s keeps the suffix", f.ID)
		}
		names = append(names, f.ID)
	}
	for _, id := range []string{"schema_field:User@contract.id", "schema_field:Address.city",
		"operation:POST /api/users"} {
		if !slices.Contains(names, id) {
			t.Errorf("missing %s", id)
		}
	}
	if len(Declared(c, c.Facts)) != 0 {
		t.Error("operations of the code are declared again")
	}
}
