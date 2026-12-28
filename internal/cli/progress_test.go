package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestAnalysisProgressStaysShort(t *testing.T) {
	events := []app.Progress{
		{Stage: "checking", Message: "looking for changes"},
		{Stage: "reading", Message: "a/First.java", Done: 1, Total: 3},
		{Stage: "reading", Message: "a/Second.java", Done: 2, Total: 3},
		{Stage: "reading", Message: "a/Third.java", Done: 3, Total: 3},
		{Stage: "saving"},
	}
	tests := []struct {
		name                 string
		interactive, verbose bool
		step                 time.Duration // between events
		lines, rewrites      int
		names                bool
	}{
		{"pipe", false, false, time.Millisecond, 3, 0, false},
		{"slow pipe", false, false, 3 * time.Second, 5, 0, false},
		{"terminal", true, false, time.Millisecond, 1, 5, false},
		{"verbose", false, true, time.Millisecond, 5, 0, true},
	}
	for _, tt := range tests {
		var out bytes.Buffer
		clock := time.Unix(0, 0)
		p := &analysisProgress{out: &out, interactive: tt.interactive, verbose: tt.verbose,
			now: func() time.Time { clock = clock.Add(tt.step); return clock }}
		for _, e := range events {
			p.event(e)
		}
		p.end()
		got := out.String()
		if strings.Count(got, "\n") != tt.lines || strings.Count(got, "\r") != tt.rewrites ||
			strings.Contains(got, ".java") != tt.names {
			t.Errorf("%s: %q", tt.name, got)
		}
	}
}
