package packs

import (
	"fmt"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// guard turns a panic of a pack into an error.
func guard(call func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return call()
}

// packGaps reports a pack that failed, once for each module it was reading.
func packGaps(pack string, frameworks []knowledge.Framework, err error) []knowledge.Gap {
	if len(frameworks) == 0 {
		frameworks = []knowledge.Framework{{}}
	}
	var out []knowledge.Gap
	for _, f := range frameworks {
		symbol := pack
		if f.Module != "" {
			symbol += ":" + f.Module
		}
		out = append(out, knowledge.Gap{
			ID:     knowledge.GapID(knowledge.GapUnsupportedSyntax, "", symbol, f.Evidence.Path),
			Reason: knowledge.GapUnsupportedSyntax, Symbol: symbol, Source: f.Evidence,
			Message: fmt.Sprintf("The %s pack failed; nothing it reads here is known: %v", pack, err),
		})
	}
	return out
}

// dropInvalid replaces each fact that is not valid by a gap that names it.
func dropInvalid(out *knowledge.Extraction) {
	kept := out.Facts[:0]
	for _, f := range out.Facts {
		err := f.Validate()
		if err == nil {
			kept = append(kept, f)
			continue
		}
		at := location(f)
		gap := knowledge.Gap{
			ID:     knowledge.GapID(knowledge.GapUnsupportedSyntax, f.Operation, f.ID, at.Path),
			Reason: knowledge.GapUnsupportedSyntax, Operation: f.Operation, Symbol: f.ID, Source: at,
			Message: fmt.Sprintf("A fact was dropped because it is not valid: %v", err),
		}
		if f.Operation != "" {
			gap.Blocks = []string{f.Operation}
		}
		out.Gaps = append(out.Gaps, gap)
	}
	out.Facts = kept
}
