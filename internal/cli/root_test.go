package cli

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestHelpAndVersionNeverOpenTheService(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"--version"}, "apiwitness version dev (commit dev)"},
		{[]string{}, "Usage:"},
		{[]string{"--help"}, "Usage:"},
		{[]string{"run", "--help"}, "--env"},
		{[]string{"scenario"}, "validate"},
		{[]string{"env", "add", "--help"}, "--set-secret"},
	}
	for _, tt := range tests {
		f := newFake()
		got := f.do(t, invocation{args: tt.args})
		if got.code != ExitOK || !strings.Contains(got.stdout, tt.want) || got.stderr != "" {
			t.Errorf("%v: %+v", tt.args, got)
		}
		if len(f.opened) != 0 {
			t.Errorf("%v: opened the service", tt.args)
		}
	}
}

func TestEveryCommandHasHelpAndAnExample(t *testing.T) {
	var walk func(cmd *cobra.Command)
	count := 0
	walk = func(cmd *cobra.Command) {
		if cmd.Name() == "help" {
			return
		}
		count++
		if cmd.Short == "" || !strings.Contains(cmd.Example, "apiwitness ") {
			t.Errorf("%s: short %q, example %q", cmd.CommandPath(), cmd.Short, cmd.Example)
		}
		for _, child := range cmd.Commands() {
			walk(child)
		}
	}
	root := NewRoot(Options{})
	walk(root)
	if count < 21 {
		t.Errorf("walked %d commands", count)
	}
}

func TestCommandLineMistakes(t *testing.T) {
	tests := [][]string{
		{"nope"}, {"--nope"}, {"scenario", "nope"}, {"show"}, {"run", "x"}, {"config", "set", "a"},
		{"config", "set", "scenarios-dir", "x", "--move", "--keep"}, {"config", "set", "editor", "x", "--move"},
		{"scenario", "validate"}, {"scenario", "validate", "a", "--file", "b"},
		{"env", "add", "local"}, {"env", "add", "local", "--url", "http://localhost", "--set-secret"},
	}
	for _, args := range tests {
		got := newFake().do(t, invocation{args: args})
		if got.code != ExitInvalid || got.stdout != "" || !strings.Contains(got.stderr, "error:") {
			t.Errorf("%v: %+v", args, got)
		}
	}
}

func TestProjectAndFolderSelection(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		wantResolved bool
	}{
		{"current folder", []string{"ops"}, true},
		{"path", []string{"ops", "--project", "./x"}, true},
		{"id", []string{"ops", "--project", "users"}, false},
	}
	for _, tt := range tests {
		f := newFake()
		if got := f.do(t, invocation{args: append(tt.args, "--scenarios-dir", "s")}); got.code != ExitOK {
			t.Fatalf("%s: %+v", tt.name, got)
		}
		if (len(f.resolved) == 1) != tt.wantResolved {
			t.Errorf("%s: resolved %v", tt.name, f.resolved)
		}
		if len(f.opened) != 1 || f.closed != 1 || !strings.HasSuffix(f.opened[0].ScenariosDir, "s") ||
			len(f.opened[0].ScenariosDir) < 3 {
			t.Errorf("%s: opened %+v, closed %d", tt.name, f.opened, f.closed)
		}
	}
}
