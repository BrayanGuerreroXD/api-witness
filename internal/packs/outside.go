package packs

import (
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// outsideNote is what a gap decided outside the repository says of itself.
const outsideNote = "Code of a library decides this, and it is not in the repository."

// markOutside marks the gaps that nothing in the repository can close: those a
// pack marked and every type that belongs to a library.
func markOutside(gaps []knowledge.Gap) {
	for i := range gaps {
		g := &gaps[i]
		g.Outside = g.Outside || g.Reason == knowledge.GapExternalType
		if g.Outside && !strings.HasSuffix(g.Message, outsideNote) {
			g.Message = strings.TrimSpace(g.Message + " " + outsideNote)
		}
	}
}
