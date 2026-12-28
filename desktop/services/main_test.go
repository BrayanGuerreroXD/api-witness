package services

import (
	"os"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/fakeagent"
)

// The test binary stands for the fake agent.
func TestMain(m *testing.M) {
	os.Exit(fakeagent.Main(m))
}
