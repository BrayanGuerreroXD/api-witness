package scenario

import (
	"strings"

	"github.com/goccy/go-yaml/lexer"
	"github.com/goccy/go-yaml/token"
)

// CommentsPreserved reports whether every comment written in original is still
// in updated (SC-5).
func CommentsPreserved(original, updated []byte) (preserved bool) {
	// A file too large or too odd to read cannot be promised anything.
	defer func() {
		if recover() != nil {
			preserved = false
		}
	}()
	if len(original) > MaxFileSize || len(updated) > MaxFileSize {
		return false
	}
	left := comments(updated)
	for text, count := range comments(original) {
		if left[text] < count {
			return false
		}
	}
	return true
}

func comments(data []byte) map[string]int {
	found := map[string]int{}
	for _, tk := range lexer.Tokenize(normalizeText(data)) {
		if tk.Type == token.CommentType {
			found[strings.TrimSpace(tk.Value)]++
		}
	}
	return found
}
