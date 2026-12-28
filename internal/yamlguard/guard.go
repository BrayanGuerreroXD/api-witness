// Package yamlguard refuses YAML that would exhaust memory when parsed. The
// parser needs memory in proportion to the square of the nesting depth, so a
// small hostile file can take the process down.
package yamlguard

import (
	"errors"

	"github.com/goccy/go-yaml/lexer"
	"github.com/goccy/go-yaml/token"
)

// MaxDepth is the deepest nesting accepted.
const MaxDepth = 64

// ErrTooDeep says that a document is nested more deeply than MaxDepth.
var ErrTooDeep = errors.New("the YAML document is nested too deeply")

// Check refuses a document before it is parsed. It reads tokens only, which
// takes memory in proportion to the size of the text.
func Check(text string) error {
	depth, lastLine := 0, 0
	for _, tk := range lexer.Tokenize(text) {
		first := tk.Position.Line != lastLine
		lastLine = tk.Position.Line
		switch tk.Type {
		case token.SequenceStartType, token.MappingStartType:
			depth++
		case token.SequenceEndType, token.MappingEndType:
			depth--
		}
		// Block style nests by indentation, and by "- - -" on one line.
		block := tk.Position.Column > 2*MaxDepth && (first || tk.Type == token.SequenceEntryType)
		if depth > MaxDepth || block {
			return ErrTooDeep
		}
	}
	return nil
}
