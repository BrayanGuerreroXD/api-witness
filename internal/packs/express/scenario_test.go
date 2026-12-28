package express

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

func TestAC_RD_1_ScenariosValidateAgainstTheFacts(t *testing.T) {
	facts := scenario.NewFacts(analyse(t, fixtureDir("users-api")).Facts)
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "testdata", "scenarios", "express-users", "*.scenario.yaml"))
	if err != nil || len(files) != 4 {
		t.Fatalf("want 4 scenarios, got %v (%v)", files, err)
	}
	wanted := []knowledge.Label{knowledge.LabelDeclared, knowledge.LabelDerived, knowledge.LabelFrameworkRule}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := scenario.Decode(file, data)
			if err != nil {
				t.Fatal(err)
			}
			report := doc.Validate(facts)
			if !report.Valid || len(report.Issues) != 0 {
				t.Errorf("issues: %+v", report.Issues)
			}
			for _, label := range report.Labels {
				// Express declares no response shape: body assertions have no evidence.
				if label.Evidence == "" {
					continue
				}
				f, ok := facts.Fact(label.Evidence)
				if !ok || label.Label != f.Label() {
					t.Errorf("%s assert %d: label %q for %q", label.StepID, label.Index, label.Label, label.Evidence)
				}
				known := false
				for _, w := range wanted {
					known = known || label.Label == w
				}
				if !known {
					t.Errorf("%s assert %d: unexpected label %q", label.StepID, label.Index, label.Label)
				}
			}
		})
	}
}
