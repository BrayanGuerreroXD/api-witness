package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs/spring"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

func testdata(parts ...string) string {
	return filepath.Join(append([]string{"..", "..", "testdata"}, parts...)...)
}

// analyse reads a fixture project with its framework pack.
func analyse(t *testing.T, dir string) knowledge.Extraction {
	t.Helper()
	root, err := project.NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reader.Build(context.Background(), root, reader.Options{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var registry packs.Registry
	if err := registry.Register(spring.Pack{}); err != nil {
		t.Fatal(err)
	}
	out, err := registry.Analyze(context.Background(), idx)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func loadFixture(t *testing.T, name string) *Contract {
	t.Helper()
	c, err := LoadFile(context.Background(), testdata("openapi", name))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range c.Facts {
		if err := f.Validate(); err != nil {
			t.Error(err)
		}
		if f.Label() != knowledge.LabelDeclared {
			t.Errorf("%s: origin %s, want declared", f.ID, f.Origin())
		}
	}
	return c
}

type difference struct {
	Code     string   `json:"code"`
	Contract string   `json:"contract"`
	Fields   []string `json:"fields"`
}

type summary struct {
	OnlyInCode     []string     `json:"only_in_code"`
	OnlyInContract []string     `json:"only_in_contract"`
	Different      []difference `json:"different"`
}

func summarise(r Report) summary {
	s := summary{OnlyInCode: []string{}, OnlyInContract: []string{}, Different: []difference{}}
	for _, e := range r.OnlyInCode {
		s.OnlyInCode = append(s.OnlyInCode, e.Fact.ID)
	}
	for _, e := range r.OnlyInContract {
		s.OnlyInContract = append(s.OnlyInContract, e.Fact.ID)
	}
	for _, d := range r.Different {
		s.Different = append(s.Different, difference{d.Code.ID, d.Contract.ID, d.Fields})
	}
	return s
}

func TestAC_OA_1_FixturesReportExactly(t *testing.T) {
	code := analyse(t, testdata("spring", "users-mvc"))
	for _, name := range []string{"matching", "incomplete", "contradictory"} {
		t.Run(name, func(t *testing.T) {
			contract := loadFixture(t, name+".yaml")
			data, err := os.ReadFile(testdata("openapi", name+".expected.json"))
			if err != nil {
				t.Fatal(err)
			}
			var want summary
			dec := json.NewDecoder(bytes.NewReader(data))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&want); err != nil {
				t.Fatal(err)
			}
			report := Compare(code.Facts, contract.Facts, code.Gaps)
			if len(report.Matched) == 0 {
				t.Error("nothing matched")
			}
			if got := summarise(report); !reflect.DeepEqual(got, want) {
				out, _ := json.MarshalIndent(got, "", "  ")
				t.Errorf("report differs:\n%s", out)
			}
		})
	}
}

func TestAC_OA_2_OptionalInContractRequiredInCode(t *testing.T) {
	code := analyse(t, testdata("spring", "users-mvc"))
	report := Compare(code.Facts, loadFixture(t, "contradictory.yaml").Facts, nil)
	i := slices.IndexFunc(report.Different, func(d Difference) bool {
		return d.Code.ID == "schema_field:CreateUserRequest.email"
	})
	if i < 0 {
		t.Fatal("no difference for the email field")
	}
	d := report.Different[i]
	if !*d.Code.Value.Required || *d.Contract.Value.Required {
		t.Errorf("required: code %v, contract %v", *d.Code.Value.Required, *d.Contract.Value.Required)
	}
	if !slices.Contains(d.Code.Conflicts, d.Contract.ID) || !slices.Contains(d.Contract.Conflicts, d.Code.ID) {
		t.Errorf("conflicts are not on both facts: %v, %v", d.Code.Conflicts, d.Contract.Conflicts)
	}
	if d.Code.Evidence[0].Source == nil || d.Contract.Evidence[0].Contract == nil {
		t.Error("a location is missing")
	}
	for _, d := range report.Different {
		if len(d.Code.Conflicts) == 0 || len(d.Contract.Conflicts) == 0 {
			t.Errorf("%s: difference without conflict", d.Code.ID)
		}
	}
}

func TestAC_OA_3_ComparingChangesNoFact(t *testing.T) {
	code := analyse(t, testdata("spring", "users-mvc"))
	contract := loadFixture(t, "contradictory.yaml")
	snapshot := func() string {
		data, err := json.Marshal([]any{code, contract.Facts})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	before := snapshot()
	first := Compare(code.Facts, contract.Facts, code.Gaps)
	if snapshot() != before {
		t.Error("comparing changed its input")
	}
	if !reflect.DeepEqual(first, Compare(code.Facts, contract.Facts, code.Gaps)) {
		t.Error("two comparisons differ")
	}
}

func TestAC_OA_5_GapsNextToDifferences(t *testing.T) {
	code := analyse(t, testdata("spring", "users-mvc"))
	gaps := []knowledge.Gap{
		{ID: "by-operation", Reason: knowledge.GapUnsupportedSyntax, Operation: "POST /api/users"},
		{ID: "by-schema", Reason: knowledge.GapExternalType, Symbol: "CreateUserRequest"},
		{ID: "elsewhere", Reason: knowledge.GapUnsupportedSyntax, Operation: "GET /api/nothing"},
	}
	report := Compare(code.Facts, loadFixture(t, "contradictory.yaml").Facts, gaps)
	want := map[string]string{
		"outcome:POST /api/users:success:201":  "by-operation",
		"schema_field:CreateUserRequest.email": "by-schema",
		"constraint:UserResponse.role:enum":    "",
	}
	for _, d := range report.Different {
		id, checked := want[d.Code.ID]
		if !checked {
			continue
		}
		var got string
		for _, g := range d.Gaps {
			got += g.ID
		}
		if got != id {
			t.Errorf("%s: gaps %q, want %q", d.Code.ID, got, id)
		}
	}
}

func TestContractFirstProjectNamesItsContract(t *testing.T) {
	code := analyse(t, testdata("spring", "generated-api"))
	found := map[string]bool{}
	for _, gap := range code.Gaps {
		if file, ok := FromGenerator(gap); ok {
			found[file] = true
		}
	}
	if !found["src/main/resources/openapi.yml"] || len(found) != 1 {
		t.Errorf("contract files = %v", found)
	}
}

func TestFromGenerator(t *testing.T) {
	gap := func(input, source string) knowledge.Gap {
		return knowledge.Gap{Reason: knowledge.GapGeneratedCode, Source: knowledge.SourceRef{Path: source},
			Message: "The type is generated by openapi-generator from " + input + " and is not in the repository."}
	}
	tests := []struct {
		name, input, source, want string
	}{
		{"plain", "api/pets.yaml", "src/main/java/A.java", "api/pets.yaml"},
		{"more follows", "api.yml and is not in the repository. Mappings may be inherited from PetsApi. It", "src/A.java", "api.yml"},
		{"module", "${project.basedir}/src/main/resources/o.yml", "svc/src/main/java/A.java", "svc/src/main/resources/o.yml"},
		{"above module", "../api.yml", "svc/src/A.java", "api.yml"},
		{"remote", "https://example.com/o.yml", "src/A.java", ""},
		{"other variable", "${api.dir}/o.yml", "src/A.java", ""},
		{"leaves project", "../../o.yml", "src/A.java", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := FromGenerator(gap(tt.input, tt.source))
			if got != tt.want || ok != (tt.want != "") {
				t.Errorf("got %q, %v; want %q", got, ok, tt.want)
			}
		})
	}
}
