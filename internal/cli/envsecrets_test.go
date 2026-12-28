package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestEnvAddWithAFailingKeyringChangesNothing(t *testing.T) {
	const secret = "hunter2-very-secret"
	tests := []struct {
		name    string
		removed []string
		url     string // of the environment after the command
	}{
		{"new", []string{"new"}, "http://localhost:9999"},
		// The fake already has "local": it is saved again as it was.
		{"local", nil, "http://localhost:8080"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake()
			f.secretErr = app.Error{Code: app.CodeInternal, Message: "no keyring for " + secret}
			got := f.do(t, invocation{
				args: []string{
					"env", "add", tt.name, "--url", "http://localhost:9999",
					"--token", "keyring:api", "--set-secret",
				},
				stdin: secret,
			})
			if got.code == 0 || strings.Contains(got.stdout+got.stderr, secret) ||
				!strings.Contains(got.stderr, "no keyring") {
				t.Fatalf("%+v", got)
			}
			if !slices.Equal(f.removed, tt.removed) || f.environment.BaseURL != tt.url {
				t.Errorf("removed %q, environment %+v", f.removed, f.environment)
			}
		})
	}
}
