package core

import (
	"strings"
	"unicode"

	"github.com/brayanguerrero/apiwitness/internal/redact"
)

// maskSource hides common secret formats in a source excerpt (SE-3). It works
// line by line after the formats that span lines, so that line numbers hold.
// Masking is best effort.
func maskSource(text string) string {
	r := redact.New()
	lines := strings.Split(r.String(text), "\n")
	for i, line := range lines {
		rest := strings.TrimLeftFunc(line, unicode.IsSpace)
		lines[i] = line[:len(line)-len(rest)] + r.Body(rest)
	}
	return strings.Join(lines, "\n")
}
