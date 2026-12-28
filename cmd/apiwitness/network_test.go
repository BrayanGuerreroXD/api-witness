package main

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// Only the runner may open connections. The address policy lives there, so
// another network client in the binary would go around it (SE-1, AC-SE-2).
func TestAC_SE_2_OnlyTheRunnerImportsANetworkClient(t *testing.T) {
	const format = `{{if not .Standard}}{{.ImportPath}} {{join .Imports " "}}{{end}}`
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", "-f", format, ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	clients := []string{"net/http", "net/smtp", "net/rpc", "crypto/tls"}
	// pflag and x/sys use the address types of net, and open nothing.
	addressTypes := []string{"github.com/spf13/pflag", "golang.org/x/sys/windows", "golang.org/x/sys/unix"}
	const runner = "github.com/brayanguerrero/apiwitness/internal/runner"
	seen := false
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		pkg, imports := fields[0], fields[1:]
		if pkg == runner {
			seen = true
			continue
		}
		for _, path := range imports {
			if slices.Contains(clients, path) || path == "net" && !slices.Contains(addressTypes, pkg) {
				t.Errorf("%s imports %s", pkg, path)
			}
		}
	}
	if !seen {
		t.Error("the runner is not part of the binary")
	}
}
