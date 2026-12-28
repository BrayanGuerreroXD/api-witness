package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"github.com/BrayanGuerreroXD/api-witness/internal/redact"
)

// maskSource hides common secret formats in a source excerpt (SE-3). It works
// line by line after the formats that span lines, so that line numbers hold.
// Masking is best effort.
func maskSource(text string) string {
	r := redact.New()
	lines := strings.Split(r.String(text), "\n")
	for i, line := range lines {
		rest := strings.TrimLeftFunc(line, unicode.IsSpace)
		lines[i] = line[:len(line)-len(rest)] + r.Code(r.Body(rest))
	}
	return strings.Join(lines, "\n")
}

// maskDocument masks every string of a JSON document that will be kept, such
// as the quotes of a trace. A document that cannot be read is dropped.
func maskDocument(document json.RawMessage, mask func(string) string) (json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("read the document to mask: %w", err)
	}
	var walk func(any) any
	walk = func(v any) any {
		switch v := v.(type) {
		case map[string]any:
			for key, item := range v {
				v[key] = walk(item)
			}
		case []any:
			for i, item := range v {
				v[i] = walk(item)
			}
		case string:
			return mask(v)
		}
		return v
	}
	return json.Marshal(walk(value))
}
