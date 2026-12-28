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

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/reader"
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

// All returns the packs sorted by name.
func (r *Registry) All() []Pack { return slices.Clone(r.packs) }

// Analyze runs every pack that detects its framework, adds the parse gaps,
// merges facts that share an id (see mergeFacts), sorts and validates every
// fact. Any pack error or invalid fact fails the whole analysis, so a caller
// keeps its previous results.
func (r *Registry) Analyze(ctx context.Context, idx *reader.Index) (knowledge.Extraction, error) {
	var out knowledge.Extraction
	fail := func(format string, args ...any) (knowledge.Extraction, error) {
		return knowledge.Extraction{}, fmt.Errorf("analyze: "+format, args...)
	}
	for _, p := range r.packs {
		if err := ctx.Err(); err != nil {
			return fail("%w", err)
		}
		frameworks, err := p.Detect(ctx, idx)
		if err != nil {
			return fail("detect with pack %q: %w", p.Name(), err)
		}
		if len(frameworks) == 0 {
			continue
		}
		found, err := p.Extract(ctx, idx, frameworks)
		if err != nil {
			return fail("extract with pack %q: %w", p.Name(), err)
		}
		out.Frameworks = append(append(out.Frameworks, frameworks...), found.Frameworks...)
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
	knowledge.SortExtraction(&out)
	// Equal entries are neighbours once sorted.
	out.Frameworks = slices.Compact(out.Frameworks)
	out.Gaps = slices.CompactFunc(out.Gaps, sameJSON[knowledge.Gap])
	var invalid []error
	for _, f := range out.Facts {
		invalid = append(invalid, f.Validate())
	}
	if err := errors.Join(invalid...); err != nil {
		return fail("%w", err)
	}
	return out, nil
}
