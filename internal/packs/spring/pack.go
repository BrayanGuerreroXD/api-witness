// Package spring reads Spring MVC and annotated WebFlux projects.
package spring

import (
	"context"
	"fmt"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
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
	a.loadModules()
	a.loadProperties()
	a.loadNamespaces()
	scopes := a.scopes(a.loadNames())
	for _, sc := range scopes {
		a.programs = append(a.programs, sc.app)
	}
	for i, sc := range scopes {
		a.enter(i, sc)
		a.loadClasses()
		a.loadMapperScans()
		a.loadHandlers()
		before := len(a.facts)
		for _, c := range a.ordered {
			if err := ctx.Err(); err != nil {
				return knowledge.Extraction{}, fmt.Errorf("extract spring facts: %w", err)
			}
			a.controller(c)
			a.routes(c)
			a.securityConfig(c)
		}
		a.validationGaps()
		a.silentControllers(before)
	}
	a.security()
	a.conflictGaps()
	return knowledge.Extraction{Facts: a.facts, Gaps: a.gapList()}, nil
}
