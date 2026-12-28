package security_test

import (
	"os"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/fakeagent"
)

// The test binary stands for the agent: no test uses one of the machine.
func TestMain(m *testing.M) {
	os.Exit(fakeagent.Main(m))
}
