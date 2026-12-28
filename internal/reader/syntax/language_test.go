package syntax

import "testing"

func TestForFile(t *testing.T) {
	tests := []struct {
		path string
		want Language
		ok   bool
	}{
		{"src/A.java", Java, true},
		{"app/main.py", Python, true},
		{"a.ts", TypeScript, true},
		{"a.mts", TypeScript, true},
		{"a.cts", TypeScript, true},
		{"a.d.ts", TypeScript, true},
		{"a.tsx", TSX, true},
		{"a.js", JavaScript, true},
		{"a.mjs", JavaScript, true},
		{"a.cjs", JavaScript, true},
		{"a.jsx", JavaScript, true},
		{"A.JAVA", Java, true},
		{"readme.md", "", false},
		{"Makefile", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		got, ok := ForFile(tt.path)
		if got != tt.want || ok != tt.ok {
			t.Errorf("ForFile(%q) = %q, %v; want %q, %v", tt.path, got, ok, tt.want, tt.ok)
		}
	}
}
