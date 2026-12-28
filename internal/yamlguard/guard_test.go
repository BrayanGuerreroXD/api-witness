package yamlguard

import (
	"errors"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	tests := []struct {
		name, text string
		deep       bool
	}{
		{"ordinary", "a:\n  b: [1, {c: 2}]\n", false},
		{"long text", "a: \"" + strings.Repeat("[", 1000) + "\"\n", false},
		{"flow", "a: " + strings.Repeat("[", 10000), true},
		{"flow maps", strings.Repeat("{a: ", 10000), true},
		{"compact sequences", strings.Repeat("- ", 10000) + "x", true},
		{"indentation", "a:\n" + strings.Repeat(" ", 500) + "b: 1\n", true},
	}
	for _, tt := range tests {
		if err := Check(tt.text); errors.Is(err, ErrTooDeep) != tt.deep {
			t.Errorf("%s: got %v", tt.name, err)
		}
	}
}
