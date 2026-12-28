package fakeagent

import (
	"os"
	"testing"
)

// The test binary stands for the program.
func TestMain(m *testing.M) {
	os.Exit(Main(m))
}
