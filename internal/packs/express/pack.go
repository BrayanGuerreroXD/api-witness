// Package express reads Express applications written in JavaScript or
// TypeScript: routers and their mounts, zod and joi schemas, the statuses the
// handlers state and the error middleware. Express declares little, so the
// pack states less than the packs of declarative frameworks.
package express

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/goccy/go-yaml"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/packs"
	"github.com/brayanguerrero/apiwitness/internal/reader"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
)

//go:embed rules.yaml
var rulesYAML []byte

const ruleDefaultStatus = "express.default-status.200"

// Pack is the Express framework pack. The zero value is ready to use.
type Pack struct{}

var _ packs.Pack = Pack{}

// Name returns "express".
func (Pack) Name() string { return "express" }

// Languages returns the source languages the pack reads.
func (Pack) Languages() []syntax.Language {
	return []syntax.Language{syntax.JavaScript, syntax.TypeScript}
}

// Rules returns the framework rules of the pack.
func (Pack) Rules() []packs.Rule {
	rules, err := loadRules()
	if err != nil {
		return nil // the file is embedded and covered by tests
	}
	return rules
}

func loadRules() ([]packs.Rule, error) {
	var data []struct {
		ID           string `yaml:"id"`
		Framework    string `yaml:"framework"`
		VersionRange string `yaml:"version_range"`
		Description  string `yaml:"description"`
		DocURL       string `yaml:"doc_url"`
		Condition    string `yaml:"condition"`
		Status       int    `yaml:"status"`
	}
	if err := yaml.Unmarshal(rulesYAML, &data); err != nil {
		return nil, fmt.Errorf("read express rules: %w", err)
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

// Capabilities states what the pack reads (RD-7). Express gives less certainty
// than other frameworks: it declares no types, no response shape and no
// default for invalid input.
func (Pack) Capabilities() []packs.Capability {
	capability := func(support packs.Support) func(string, string) packs.Capability {
		return func(name, note string) packs.Capability {
			return packs.Capability{Name: name, Support: support, Note: note}
		}
	}
	yes, partial, no := capability(packs.Supported), capability(packs.Partial), capability(packs.Unsupported)
	return []packs.Capability{
		partial("overall certainty", "Express gives less certainty: it declares no types, no response shape and no status for invalid input"),
		yes("app and Router methods, router.route, chains and arrays of paths", ""),
		yes("routers mounted across files with literal prefixes or constants", ""),
		yes("zod and joi schemas used by a validation middleware or parsed in a handler", ""),
		yes("status from res.status and res.sendStatus with literals", ""),
		partial("error middleware", "statuses chosen by class or by a literal status of the error are read; others are gaps"),
		partial("request bodies without a schema", "the fields a handler reads are hypotheses"),
		partial("authentication", "middleware is recognised by its name; what it checks is not read"),
		partial("calls", "followed while the class of the object is known, to depth 8"),
		yes("route tables: loops over a written list whose paths are taken from its items", ""),
		no("routes composed in loops or from configuration", "reported as a gap; a literal default is used with a gap"),
		no("wildcard, optional and regular expression paths", "reported as a gap"),
		no("status computed at run time", "reported as a gap"),
		no("other validation libraries", "reported as a gap"),
		no("response shapes", "Express declares none"),
	}
}

// Extract reads the facts and gaps of the Express modules.
func (Pack) Extract(ctx context.Context, idx *reader.Index, fws []knowledge.Framework) (knowledge.Extraction, error) {
	rules, err := loadRules()
	if err != nil {
		return knowledge.Extraction{}, err
	}
	a := newAnalysis(ctx, idx, fws, rules)
	defer a.close()
	a.collect()
	a.mount()
	if err := ctx.Err(); err != nil {
		return knowledge.Extraction{}, fmt.Errorf("extract express facts: %w", err)
	}
	return knowledge.Extraction{Facts: a.facts, Gaps: a.gapList()}, nil
}
