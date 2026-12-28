package core

import (
	"path/filepath"
	"testing"
)

func TestTextProgramIsAnExecutable(t *testing.T) {
	program, err := textProgram(editorHost{}, nil)
	if err != nil || len(program) != 1 || !filepath.IsAbs(program[0]) || !isRegularFile(program[0]) {
		t.Errorf("got %q, %v", program, err)
	}
}
