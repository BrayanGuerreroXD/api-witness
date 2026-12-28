//go:build windows

package main

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

// The installer's PATH script, run without touching the registry.
func TestPathScriptKeepsOtherEntries(t *testing.T) {
	const dir = `C:\Apps\ApiWitness`
	long := strings.Repeat(`C:\a-rather-long-folder-name;`, 80) + `%USERPROFILE%\bin`
	tests := []struct{ name, action, current, want string }{
		{"add to empty", "add", "", dir},
		{"add keeps variables and length", "add", long, long + ";" + dir},
		{"add twice", "add", `C:\x;c:\apps\apiwitness\`, `C:\x;c:\apps\apiwitness\`},
		{"remove", "remove", `C:\x;` + dir + `;C:\y`, `C:\x;C:\y`},
		{"remove the only entry", "remove", dir, ""},
		{"remove what is absent", "remove", `C:\x;;C:\y;`, `C:\x;;C:\y;`},
		{"a longer folder is not ours", "remove", dir + `Tools`, dir + `Tools`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := exec.CommandContext(context.Background(), "powershell",
				"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
				"-File", "../../../desktop/build/installer/path.ps1",
				"-Action", tt.action, "-Directory", dir, "-Current", tt.current).CombinedOutput()
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			// Output ends with a line break.
			if got := strings.TrimRight(string(out), "\r\n"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
