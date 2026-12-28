package fastapi

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"

	"github.com/goccy/go-yaml"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
)

//go:embed rules.yaml
var rulesFile []byte

const (
	successRule      = "fastapi.default.200"
	invalidInputRule = "fastapi.validation.422"
)

type knowledgeRule = packs.Rule

type ruleEntry struct {
	ID           string `yaml:"id"`
	VersionRange string `yaml:"version_range"`
	Condition    string `yaml:"condition"`
	Status       int    `yaml:"status"`
	Description  string `yaml:"description"`
	DocURL       string `yaml:"doc_url"`
}

func loadRules() (map[string]packs.Rule, error) {
	var entries []ruleEntry
	if err := yaml.UnmarshalWithOptions(rulesFile, &entries, yaml.Strict()); err != nil {
		return nil, fmt.Errorf("read the FastAPI rules: %w", err)
	}
	out := map[string]packs.Rule{}
	for _, e := range entries {
		out[e.ID] = packs.Rule{ID: e.ID, Framework: framework, VersionRange: e.VersionRange,
			Condition: knowledge.Condition(e.Condition), Status: e.Status,
			Description: e.Description, DocURL: e.DocURL}
	}
	return out, nil
}

// Rules returns the documented behaviours, sorted by id.
func (p *Pack) Rules() []packs.Rule {
	var out []packs.Rule
	for _, id := range slices.Sorted(maps.Keys(p.rules)) {
		out = append(out, p.rules[id])
	}
	return out
}

// byRule emits an outcome a rule states for the version of the file's module.
// The version is recorded only when it lies in the range of the rule.
func (a *analysis) byRule(operation, id, file string, trigger knowledge.SourceRef) {
	rule, ok := a.rules[id]
	if !ok {
		return
	}
	version, _ := a.version(file)
	if holds, err := packs.MatchVersion(rule.VersionRange, version); err != nil || !holds {
		version = ""
	}
	a.outcome(operation, rule.Condition, rule.Status, ruleEvidence(rule, version, trigger))
}
