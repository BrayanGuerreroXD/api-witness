package spring

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

func TestAC_RD_8_BothImplementationsAreListed(t *testing.T) {
	out := analyse(t, fixtureDir("ambiguous"))
	i := slices.IndexFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Reason == knowledge.GapMultipleImplementations })
	if i < 0 {
		t.Fatal("no multiple_implementations gap")
	}
	var symbols []string
	for _, c := range out.Gaps[i].Candidates {
		symbols = append(symbols, c.Symbol)
	}
	want := []string{"PremiumOrderService.create", "StandardOrderService.create"}
	if !slices.Equal(symbols, want) {
		t.Errorf("candidates = %v, want %v", symbols, want)
	}
	if blocks := out.Gaps[i].Blocks; !slices.Equal(blocks, []string{"POST /api/orders"}) {
		t.Errorf("blocks = %v", blocks)
	}
}

func TestAC_KM_5_UnknownVersionMakesRulesHypotheses(t *testing.T) {
	source := `package demo;
import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.*;
@RestController
class UserController {
    @PostMapping("/users")
    void create(@Valid @RequestBody User user) {}
}
record User(String name) {}
`
	for name, tt := range map[string]struct {
		version string
		want    knowledge.Origin
	}{
		"detected":     {"<version>3.2.0</version>", knowledge.OriginFrameworkRule},
		"undetected":   {"", knowledge.OriginHypothesis},
		"out of range": {"<version>9.0.0</version>", knowledge.OriginHypothesis},
	} {
		t.Run(name, func(t *testing.T) {
			pom := `<project><parent><artifactId>spring-boot-starter-parent</artifactId>` + tt.version +
				`</parent><dependencies><dependency><artifactId>spring-boot-starter-web</artifactId></dependency></dependencies></project>`
			facts := factsByID(analyse(t, write(t, map[string]string{"pom.xml": pom, "src/main/java/demo/UserController.java": source})))
			for _, id := range []string{"outcome:POST /users:invalid_input:400", "outcome:POST /users:success:200"} {
				f, ok := facts[id]
				if !ok || f.Origin() != tt.want {
					t.Errorf("%s: found %v, origin %s, want %s", id, ok, f.Origin(), tt.want)
				}
			}
		})
	}
}

func TestScenariosValidateAgainstUsersMVC(t *testing.T) {
	facts := scenario.NewFacts(analyse(t, fixtureDir("users-mvc")).Facts)
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "testdata", "scenarios", "users-mvc", "*.scenario.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no scenarios: %v", err)
	}
	for _, file := range files {
		data, err := os.ReadFile(filepath.Clean(file))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := scenario.Decode(file, data)
		if err != nil {
			t.Fatal(err)
		}
		report := scenario.Validate(doc.Scenario, facts)
		if !report.Valid || len(report.Issues) > 0 {
			t.Errorf("%s: %+v", filepath.Base(file), report.Issues)
		}
		for _, l := range report.Labels {
			kind, _, _ := strings.Cut(l.Evidence, ":")
			want := knowledge.LabelDeclared
			switch {
			case strings.Contains(l.Evidence, ":exception:") || strings.HasSuffix(l.Evidence, ":enum"):
				want = knowledge.LabelDerived
			case kind == "outcome" && (strings.HasSuffix(l.Evidence, ":200") || strings.HasSuffix(l.Evidence, ":400")):
				want = knowledge.LabelFrameworkRule
			}
			if l.Label != want {
				t.Errorf("%s %s[%d]: label %q, want %q", filepath.Base(file), l.StepID, l.Index, l.Label, want)
			}
		}
	}
}

func TestAC_RD_6_AnalysisIsDeterministic(t *testing.T) {
	for _, fixture := range fixtures {
		first, err := json.Marshal(analyse(t, fixtureDir(fixture)))
		if err != nil {
			t.Fatal(err)
		}
		second, err := json.Marshal(analyse(t, fixtureDir(fixture)))
		if err != nil {
			t.Fatal(err)
		}
		if string(first) != string(second) {
			t.Errorf("%s: two analyses differ", fixture)
		}
	}
}

func TestRulesAreData(t *testing.T) {
	rules, err := loadRules()
	if err != nil || len(rules) != 2 {
		t.Fatalf("rules = %v, %v", rules, err)
	}
	for _, r := range rules {
		if r.ID == "" || r.VersionRange == "" || r.DocURL == "" || r.Status == 0 || !r.Condition.Valid() {
			t.Errorf("incomplete rule %+v", r)
		}
	}
	if (Pack{}).Name() != "spring" || len(Pack{}.Capabilities()) == 0 || len(Pack{}.Rules()) != 2 {
		t.Error("pack description is incomplete")
	}
}

func TestGenericEnvelopesKeepTheirArguments(t *testing.T) {
	facts := factsByID(analyse(t, fixtureDir("envelope")))
	for id, want := range map[string]string{
		"response_schema:GET /tree:success":            "ref:Envelope<array<Menu>>",
		"schema_field:Envelope<array<Menu>>.data":      "array<ref:Menu>",
		"schema_field:Envelope<map<array<Menu>>>.data": "map<array<ref:Menu>>",
	} {
		if got := facts[id].Value.Type; got != want {
			t.Errorf("%s: type %q, want %q", id, got, want)
		}
	}
}
