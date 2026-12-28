package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTree creates files below root from slash-separated paths.
func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// fakeProject is a repository whose only dependency is a local module with the
// given files. Nothing is downloaded.
func fakeProject(t *testing.T, libFiles map[string]string) string {
	t.Helper()
	for key, value := range map[string]string{"GOFLAGS": "", "GOWORK": "off", "GOPROXY": "off", "GOTOOLCHAIN": "local"} {
		t.Setenv(key, value)
	}
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"go.mod":              "module example.com/app\n\ngo 1.26\n\nrequire example.com/lib v1.0.0\n\nreplace example.com/lib => ./lib\n",
		"cmd/apiwitness/a.go": "package main\n\nimport _ \"example.com/lib\"\n\nfunc main() {}\n",
		"lib/go.mod":          "module example.com/lib\n\ngo 1.26\n",
		"lib/lib.go":          "package lib\n",
	})
	for name, content := range libFiles {
		writeTree(t, root, map[string]string{"lib/" + name: content})
	}
	return root
}

const exceptionsPath = "internal/devtools/licenses/exceptions.json"

func TestAC_QR_3_DisallowedLicenceFails(t *testing.T) {
	tests := []struct {
		name       string
		lib        map[string]string
		exceptions string
		wantErr    bool
		want       string
	}{
		{name: "allowed", lib: map[string]string{"LICENSE": mitText}, want: "0 denied"},
		{name: "gpl", lib: map[string]string{"LICENSE": gplText}, wantErr: true, want: "DENIED example.com/lib v1.0.0: GPL"},
		{name: "gpl beside mit", lib: map[string]string{"LICENSE": mitText, "COPYING": gplText}, wantErr: true, want: "GPL, MIT"},
		{name: "no licence", wantErr: true, want: "unclassified"},
		{name: "one unreadable file", lib: map[string]string{"LICENSE": mitText, "LICENSE-X": "secret"}, wantErr: true, want: "unclassified"},
		{name: "inventory and logo do not decide", lib: map[string]string{"LICENSE": mitText, "LICENSE-3RD-PARTY.md": gplText, "LICENSE-LOGO": "a link"}, want: "0 denied"},
		{
			name:       "excepted",
			lib:        map[string]string{"LICENSE": gplText},
			exceptions: `{"exceptions":[{"name":"example.com/lib","reason":"owner decision"}]}`,
			want:       "excepted example.com/lib v1.0.0 (GPL): owner decision",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := fakeProject(t, tt.lib)
			if tt.exceptions != "" {
				writeTree(t, root, map[string]string{exceptionsPath: tt.exceptions})
			}
			notices := filepath.Join(t.TempDir(), "THIRD_PARTY_NOTICES")
			var out bytes.Buffer
			err := run(t.Context(), []string{"-root", root, "-notices", notices}, &out)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v\n%s", err, tt.wantErr, out.String())
			}
			if !strings.Contains(out.String(), tt.want) {
				t.Errorf("output %q does not contain %q", out.String(), tt.want)
			}
			data, err := os.ReadFile(notices)
			if tt.wantErr {
				if err == nil {
					t.Error("notices written although the check failed")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"Go standard library", "example.com/lib v1.0.0"} {
				if !strings.Contains(string(data), want) {
					t.Errorf("notices do not contain %q", want)
				}
			}
		})
	}
}

func TestLoadExceptions(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
		want    int
	}{
		{name: "empty", content: `{"exceptions":[]}`},
		{name: "with reason", content: `{"exceptions":[{"name":"a","reason":"why"}]}`, want: 1},
		{name: "no reason", content: `{"exceptions":[{"name":"a"}]}`, wantErr: true},
		{name: "blank reason", content: `{"exceptions":[{"name":"a","reason":"  "}]}`, wantErr: true},
		{name: "no name", content: `{"exceptions":[{"reason":"why"}]}`, wantErr: true},
		{name: "unknown field", content: `{"exceptons":[]}`, wantErr: true},
		{name: "not json", content: `nope`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTree(t, dir, map[string]string{"e.json": tt.content})
			got, err := loadExceptions(filepath.Join(dir, "e.json"))
			if (err != nil) != tt.wantErr || len(got) != tt.want {
				t.Errorf("got %v, error %v", got, err)
			}
		})
	}
	if got, err := loadExceptions(filepath.Join(t.TempDir(), "missing.json")); err != nil || len(got) != 0 {
		t.Errorf("missing file: got %v, error %v", got, err)
	}
}
