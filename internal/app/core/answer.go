package core

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// maxWords is the most of an agent's own text that is kept.
const maxWords = 500

// cannotShow starts the line with which an agent says that the repository
// cannot show what a gap asks.
const cannotShow = "CANNOT SHOW:"

// keepWords adds to a view what an agent with no accepted trace said. Its text
// is masked before it is cut, so that no secret is split and left readable.
func (s *Service) keepWords(view app.InvestigationView, words string) app.InvestigationView {
	if view.Result.Accepted {
		return view
	}
	masked := strings.TrimSpace(s.opts.Mask(words))
	for line := range strings.Lines(masked) {
		// An agent may dress the line up as a heading or in bold.
		line = strings.Trim(strings.TrimSpace(line), "*#> ")
		if reason, ok := strings.CutPrefix(line, cannotShow); ok {
			view.CannotShow = cut(strings.Trim(reason, "* "))
		}
	}
	view.AgentWords = cut(masked)
	return view
}

// cut keeps the first characters of a text.
func cut(text string) string {
	if r := []rune(text); len(r) > maxWords {
		return string(r[:maxWords-3]) + "..."
	}
	return text
}
