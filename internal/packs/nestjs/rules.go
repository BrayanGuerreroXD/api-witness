package nestjs

import (
	_ "embed"
	"fmt"
	"slices"

	"github.com/goccy/go-yaml"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
)

//go:embed rules.yaml
var rulesYAML []byte

const (
	ruleDefaultStatus = "nestjs.default-status.200"
	rulePostStatus    = "nestjs.default-status.201"
	ruleValidation    = "nestjs.validation-pipe.400"
	ruleParsePipe     = "nestjs.parse-pipe.400"
)

type ruleData struct {
	ID           string `yaml:"id"`
	Framework    string `yaml:"framework"`
	VersionRange string `yaml:"version_range"`
	Description  string `yaml:"description"`
	DocURL       string `yaml:"doc_url"`
	Condition    string `yaml:"condition"`
	Status       int    `yaml:"status"`
}

// loadRules reads the embedded rule file.
func loadRules() ([]packs.Rule, error) {
	var data []ruleData
	if err := yaml.Unmarshal(rulesYAML, &data); err != nil {
		return nil, fmt.Errorf("read nestjs rules: %w", err)
	}
	out := make([]packs.Rule, 0, len(data))
	for _, r := range data {
		out = append(out, packs.Rule{
			ID: r.ID, Framework: r.Framework, VersionRange: r.VersionRange, Description: r.Description,
			DocURL: r.DocURL, Condition: knowledge.Condition(r.Condition), Status: r.Status,
		})
	}
	return out, nil
}

// ruleEvidence cites a rule triggered by a source line. A version outside the
// range of the rule counts as not detected, so that the fact is a hypothesis.
func (a *analysis) ruleEvidence(id string, trigger knowledge.SourceRef) knowledge.Evidence {
	i := slices.IndexFunc(a.rules, func(r packs.Rule) bool { return r.ID == id })
	r := a.rules[i]
	version := a.versionOf(trigger.Path)
	if ok, err := packs.MatchVersion(r.VersionRange, version); err != nil || !ok {
		version = ""
	}
	return knowledge.Evidence{Type: knowledge.EvidenceRule, Rule: &knowledge.RuleRef{
		ID: r.ID, Framework: r.Framework, VersionRange: r.VersionRange, DetectedVersion: version,
		DocURL: r.DocURL, Trigger: trigger,
	}}
}
