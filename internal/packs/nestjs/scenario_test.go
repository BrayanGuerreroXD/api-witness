package nestjs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

func TestAC_RD_1_ScenariosValidateAgainstTheFacts(t *testing.T) {
	facts := scenario.NewFacts(analyse(t, fixtureDir("users-api")).Facts)
	files, err := filepath.Glob(filepath.Join(fixtureDir(""), "..", "scenarios", "nestjs-users", "*.scenario.yaml"))
	if err != nil || len(files) != 4 {
		t.Fatalf("want 4 scenarios, got %v (%v)", files, err)
	}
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
			if report := doc.Validate(facts); !report.Valid || len(report.Issues) != 0 {
				t.Errorf("issues: %+v", report.Issues)
			}
		})
	}
}
