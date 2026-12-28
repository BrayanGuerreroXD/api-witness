// Package packs defines what a framework pack is and runs the registered ones
// over a project index. The packs themselves live in sub-folders; the registry
// receives them and imports none.
package packs

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// Support is how far a pack handles a capability.
type Support string

// The support levels.
const (
	Supported   Support = "supported"
	Partial     Support = "partial"
	Unsupported Support = "unsupported"
)

// Capability states what a pack does with one feature (RD-7).
type Capability struct {
	Name    string
	Support Support
	Note    string
}

// Rule is a behaviour the framework documents, as data (RD-10). An empty
// VersionRange holds for every version; see MatchVersion.
type Rule struct {
	ID, Framework, VersionRange, Description, DocURL string
	Condition                                        knowledge.Condition
	Status                                           int
}

// Pack reads one framework. Detect returns one entry for each module that uses
// it, or none. Extract is called only when Detect found something.
type Pack interface {
	Name() string
	Capabilities() []Capability
	Rules() []Rule
	Detect(ctx context.Context, idx *reader.Index) ([]knowledge.Framework, error)
	Extract(ctx context.Context, idx *reader.Index, fws []knowledge.Framework) (knowledge.Extraction, error)
}

// Registry holds the packs of the program. The zero value is empty and ready.
// Register every pack before using the registry from several goroutines.
type Registry struct{ packs []Pack }

// Register adds a pack. Names must be unique.
func (r *Registry) Register(p Pack) error {
	if p == nil || p.Name() == "" {
		return errors.New("register pack: a pack needs a name")
	}
	i, found := slices.BinarySearchFunc(r.packs, p.Name(), func(have Pack, name string) int {
		return strings.Compare(have.Name(), name)
	})
	if found {
		return fmt.Errorf("register pack %q: already registered", p.Name())
	}
	r.packs = slices.Insert(r.packs, i, p)
	return nil
}

// Languages returns the source languages the packs read, to be passed to
// reader.Options. It is nil, meaning every language, when there is no pack or
// one of them does not say which it reads with a method
// "Languages() []syntax.Language".
func (r *Registry) Languages() []syntax.Language {
	var out []syntax.Language
	for _, p := range r.packs {
		stated, ok := p.(interface{ Languages() []syntax.Language })
		if !ok {
			return nil
		}
		out = append(out, stated.Languages()...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// All returns the packs sorted by name.
func (r *Registry) All() []Pack { return slices.Clone(r.packs) }

// Analyze runs every pack that detects its framework, adds the parse gaps,
// merges facts that share an id (see mergeFacts), sorts and validates every
// fact. One failure does not lose the rest: a pack that returns an error or
// panics, and a fact that is not valid, are each replaced by a gap. Only
// cancellation makes the analysis fail, so that a caller keeps its previous
// results.
func (r *Registry) Analyze(ctx context.Context, idx *reader.Index) (knowledge.Extraction, error) {
	var out knowledge.Extraction
	apart := newSeparation()
	fail := func(format string, args ...any) (knowledge.Extraction, error) {
		return knowledge.Extraction{}, fmt.Errorf("analyze: "+format, args...)
	}
	for _, p := range r.packs {
		if err := ctx.Err(); err != nil {
			return fail("%w", err)
		}
		var frameworks []knowledge.Framework
		err := guard(func() (err error) {
			frameworks, err = p.Detect(ctx, idx)
			return err
		})
		if err != nil {
			out.Gaps = append(out.Gaps, packGaps(p.Name(), nil, err)...)
			continue
		}
		if len(frameworks) == 0 {
			continue
		}
		var found knowledge.Extraction
		err = guard(func() (err error) {
			found, err = p.Extract(ctx, idx, frameworks)
			return err
		})
		out.Frameworks = append(out.Frameworks, frameworks...)
		if err != nil {
			out.Gaps = append(out.Gaps, packGaps(p.Name(), frameworks, err)...)
			continue
		}
		found = apart.apply(p.Name(), frameworks, found)
		out.Frameworks = append(out.Frameworks, found.Frameworks...)
		out.Facts = append(out.Facts, found.Facts...)
		out.Gaps = append(out.Gaps, found.Gaps...)
	}
	if err := ctx.Err(); err != nil {
		return fail("%w", err)
	}
	out.Gaps = append(out.Gaps, idx.ParseGaps()...)
	facts, err := mergeFacts(out.Facts)
	if err != nil {
		return fail("%w", err)
	}
	out.Facts = facts
	dropInvalid(&out)
	knowledge.SortExtraction(&out)
	// Equal entries are neighbours once sorted.
	out.Frameworks = slices.Compact(out.Frameworks)
	out.Gaps = slices.CompactFunc(out.Gaps, sameJSON[knowledge.Gap])
	return out, nil
}
