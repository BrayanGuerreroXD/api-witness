package cli

import (
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// progressEvery is the least time between two lines of one stage when stderr is
// not a terminal.
const progressEvery = 2 * time.Second

// stageReading is the stage whose messages are file names.
const stageReading = "reading"

// analysisProgress keeps the progress of an analysis short: a terminal shows
// one line that is rewritten, anything else one line per stage and a few inside
// a long one. With verbose every event and file name is printed.
type analysisProgress struct {
	out                  io.Writer
	interactive, verbose bool
	now                  func() time.Time

	stage string
	last  time.Time
	width int // of the line a terminal shows
}

func (p *analysisProgress) event(e app.Progress) {
	line := clean(e.Stage)
	if e.Total > 0 {
		line += fmt.Sprintf(" %d/%d", e.Done, e.Total)
	}
	if e.Message != "" && (p.verbose || e.Stage != stageReading) {
		line += ": " + clean(e.Message)
	}
	switch {
	case p.verbose:
		fmt.Fprintln(p.out, line)
	case p.interactive:
		width := utf8.RuneCountInString(line)
		fmt.Fprint(p.out, "\r"+line+strings.Repeat(" ", max(0, p.width-width)))
		p.width = width
	default:
		now := p.now()
		if e.Stage == p.stage && now.Sub(p.last) < progressEvery {
			return
		}
		p.stage, p.last = e.Stage, now
		fmt.Fprintln(p.out, line)
	}
}

// end leaves the rewritten line, so that what follows starts on its own.
func (p *analysisProgress) end() {
	if p.width > 0 {
		fmt.Fprintln(p.out)
		p.width = 0
	}
}
