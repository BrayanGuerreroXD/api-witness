package core

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// host is a machine with the given programs on PATH and files on disk.
func host(onPath map[string]string, files ...string) editorHost {
	return editorHost{
		lookPath: func(name string) (string, error) {
			if path, ok := onPath[name]; ok {
				return path, nil
			}
			return "", errors.New("not found")
		},
		isFile: func(path string) bool { return slices.Contains(files, path) },
		textProgram: func(editorHost) ([]string, error) {
			return []string{"notepad.exe"}, nil
		},
	}
}

func TestEditorCommand(t *testing.T) {
	file := filepath.Join("p", "a & b.py")
	shim := filepath.Join("vs", "bin", "code.cmd")
	exe := filepath.Join("vs", "Code.exe")
	code := host(map[string]string{"code": shim}, exe)
	spaced := filepath.Join("Program Files", "ed.exe")
	// The script of VS Code on Linux takes Linux paths, also in WSL, where the
	// Windows program lies beside it.
	script := filepath.Join("vs", "bin", "code")
	wsl := host(map[string]string{"code": script}, exe)
	installed := host(nil, exe)
	installed.vsCode = exe
	other := host(map[string]string{"ed": "ed.exe", "npp": "npp.exe", spaced: spaced, "run": "run.bat"}, spaced)

	tests := []struct {
		name, setting string
		host          editorHost
		want          []string
		code          string
	}{
		{"code on path", "", code, []string{exe, "-g", file + ":7"}, ""},
		{"code script is run as it is", "", wsl, []string{script, "-g", file + ":7"}, ""},
		{"code not on path", "", installed, []string{exe, "-g", file + ":7"}, ""},
		{"no code", "", other, []string{"notepad.exe", file}, ""},
		{"configured code", "code --reuse-window", code, []string{exe, "--reuse-window", "-g", file + ":7"}, ""},
		{"plain program", "ed", other, []string{"ed.exe", file}, ""},
		{"placeholders", `npp -n{line} "{file}"`, other, []string{"npp.exe", "-n7", file}, ""},
		{"quoted path", `"` + spaced + `" -x`, other, []string{spaced, "-x", file}, ""},
		{"unquoted path", spaced, other, []string{spaced, file}, ""},
		{"shell syntax stays text", "ed && calc", other, []string{"ed.exe", "&&", "calc", file}, ""},
		{"batch editor", "run", other, nil, app.CodeBlockedByPolicy},
		{"missing editor", "nothing", other, nil, app.CodeInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := editorCommand(tt.host, tt.setting, file, 7)
			if tt.code != "" {
				wantCode(t, err, tt.code)
				return
			}
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestEditorNeverRunsTheFile(t *testing.T) {
	for _, name := range []string{"tool.bat", "tool.py", "tool.exe"} {
		got, err := editorCommand(host(nil), "", name, 0)
		if err != nil || got[0] == name {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
}

func TestOpenInEditorStaysInTheProject(t *testing.T) {
	f := newFixture(t)
	id := f.analyze().ID
	outside := filepath.Join(filepath.Dir(f.root), "secret.txt")
	write(t, outside, "x")

	tests := []struct{ name, path, code string }{
		{"parent folder", "../secret.txt", app.CodeOutsideProject},
		{"absolute", outside, app.CodeOutsideProject},
		{"missing", "src/none.py", app.CodeNotFound},
		{"folder", "src", app.CodeInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := f.OpenInEditor(context.Background(), app.OpenInEditorRequest{ProjectID: id, Path: tt.path})
			wantCode(t, err, tt.code)
		})
	}
}
