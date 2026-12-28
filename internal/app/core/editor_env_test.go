package core

import (
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestEditorFromTheEnvironment(t *testing.T) {
	machine := host(map[string]string{"gedit": "/usr/bin/gedit", "subl": "/usr/bin/subl", "emacs": "/usr/bin/emacs"})
	machine.textProgram = nil

	tests := []struct {
		name, visual, editor string
		want                 []string
		message              string
	}{
		{"visual first", "subl -w", "gedit", []string{"/usr/bin/subl", "-w", "f.py"}, ""},
		{"terminal visual, graphical editor", "vim", "gedit", []string{"/usr/bin/gedit", "f.py"}, ""},
		{"emacs window", "", "emacs", []string{"/usr/bin/emacs", "f.py"}, ""},
		{"emacs in a terminal", "", "emacs -nw", nil, "terminal editor"},
		{"terminal editor", "", "nano", nil, `$EDITOR names "nano"`},
		{"file opener", "xdg-open", "", nil, "terminal editor"},
		{"nothing set", "", "", nil, "no editor is configured"},
		{"not installed", "kate", "", nil, "was not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := map[string]string{"VISUAL": tt.visual, "EDITOR": tt.editor}
			h := machine
			h.textProgram = func(h editorHost) ([]string, error) {
				return environmentEditor(h, func(name string) string { return env[name] })
			}
			got, err := editorCommand(h, "", "f.py", 3)
			if tt.message != "" {
				wantCode(t, err, app.CodeInvalidInput)
				if err != nil && !strings.Contains(err.Error(), tt.message) {
					t.Errorf("error %q does not say %q", err, tt.message)
				}
				return
			}
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestVSCodeInstall(t *testing.T) {
	getenv := func(string) string { return "base" }
	if got := vsCodeInstall("windows", getenv); !strings.HasSuffix(got, "Code.exe") {
		t.Errorf("windows: %q", got)
	}
	if got := vsCodeInstall("darwin", getenv); !strings.HasPrefix(got, "/Applications/") {
		t.Errorf("darwin: %q", got)
	}
	if got := vsCodeInstall("linux", getenv); got != "" {
		t.Errorf("linux: %q", got)
	}
}
