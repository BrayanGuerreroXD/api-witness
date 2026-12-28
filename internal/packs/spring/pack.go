// Package spring reads Spring MVC and annotated WebFlux projects.
package spring

import (
	"context"
	"fmt"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/packs"
	"github.com/brayanguerrero/apiwitness/internal/reader"
)

// Pack is the Spring framework pack. The zero value is ready to use.
type Pack struct{}

var _ packs.Pack = Pack{}

// Name returns "spring".
func (Pack) Name() string { return "spring" }

// Rules returns the framework rules of the pack.
func (Pack) Rules() []packs.Rule {
	rules, err := loadRules()
	if err != nil {
		return nil // the file is embedded and covered by tests
	}
	return rules
}

// Extract reads the facts and gaps of the Spring modules.
func (Pack) Extract(ctx context.Context, idx *reader.Index, _ []knowledge.Framework) (knowledge.Extraction, error) {
	rules, err := loadRules()
	if err != nil {
		return knowledge.Extraction{}, err
	}
	a := newAnalysis(ctx, idx, rules)
	a.loadClasses()
	a.loadModules()
	a.loadProperties()
	a.loadHandlers()
	for _, c := range a.ordered {
		if err := ctx.Err(); err != nil {
			return knowledge.Extraction{}, fmt.Errorf("extract spring facts: %w", err)
		}
		a.controller(c)
		a.routes(c)
		a.securityConfig(c)
	}
	a.security()
	a.validationGaps()
	a.silentControllers()
	return knowledge.Extraction{Facts: a.facts, Gaps: a.gapList()}, nil
}
