package core

import (
	"path/filepath"
	"testing"
)

func TestTextProgramIsAnExecutable(t *testing.T) {
	program, err := textProgram()
	if err != nil || !filepath.IsAbs(program) || !isRegularFile(program) {
		t.Errorf("got %q, %v", program, err)
	}
}
