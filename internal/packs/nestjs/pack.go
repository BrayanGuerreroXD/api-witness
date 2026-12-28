// Package nestjs reads NestJS projects: controllers, parameters, DTO classes,
// outcomes, calls and guards, from the source alone.
package nestjs

import (
	"context"
	"fmt"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

const framework = "nestjs"

// Pack is the NestJS framework pack. The zero value is ready to use.
type Pack struct{}

var _ packs.Pack = Pack{}

// Name returns "nestjs".
func (Pack) Name() string { return framework }

// Languages returns the source languages the pack reads.
func (Pack) Languages() []syntax.Language { return []syntax.Language{syntax.TypeScript} }

// Rules returns the framework rules of the pack.
func (Pack) Rules() []packs.Rule {
	rules, err := loadRules()
	if err != nil {
		return nil // the file is embedded and covered by tests
	}
	return rules
}

// Extract reads the facts and gaps of the NestJS applications.
func (Pack) Extract(ctx context.Context, idx *reader.Index, fws []knowledge.Framework) (knowledge.Extraction, error) {
	rules, err := loadRules()
	if err != nil {
		return knowledge.Extraction{}, err
	}
	a := newAnalysis(idx, rules, fws)
	a.loadClasses()
	apps := a.applications()
	for i, app := range apps {
		if err := ctx.Err(); err != nil {
			return knowledge.Extraction{}, fmt.Errorf("extract nestjs facts: %w", err)
		}
		a.enter(i, app)
		a.loadGraph()
		for _, g := range app.settingGaps {
			a.gap(g.Reason, g.Symbol, g.Message, "", g.Source)
		}
		a.chosenGaps()
		for _, c := range a.graph.controllers {
			a.seen["registered "+classKey(c.file, c.node)] = true
			a.controller(c)
		}
	}
	a.conflictGaps()
	a.unreadProject()
	return knowledge.Extraction{Facts: a.facts, Gaps: a.gapList()}, nil
}
