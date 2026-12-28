package cli

import (
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestScenarioFolderChoice(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		stdin       string
		interactive bool
		files       int
		exit        int
		existing    string
	}{
		{name: "no files", files: 0},
		{name: "flag move", args: []string{"--move"}, files: 2, existing: app.FolderMove},
		{name: "flag keep", args: []string{"--keep"}, files: 2, existing: app.FolderKeep},
		{name: "asked", stdin: "keep\n", interactive: true, files: 2, existing: app.FolderKeep},
		{name: "bad answer", stdin: "x\n", interactive: true, files: 2, exit: 2},
		{name: "no terminal", files: 2, exit: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake()
			f.folder.Files = tt.files
			got := f.do(t, invocation{
				args:  append([]string{"config", "set", "scenarios-dir", "new"}, tt.args...),
				stdin: tt.stdin, interactive: tt.interactive,
			})
			saved := f.setConfig.Key != ""
			if got.code != tt.exit || saved != (tt.exit == 0) || f.setConfig.Existing != tt.existing {
				t.Fatalf("%+v %+v", got, f.setConfig)
			}
			if tt.exit != 0 && (!strings.Contains(got.stderr, "--move") || !strings.Contains(got.stderr, "--keep")) {
				t.Errorf("stderr = %q", got.stderr)
			}
			if saved && (f.setConfig.Value == "new" || !strings.HasSuffix(f.setConfig.Value, "new")) {
				t.Errorf("value = %q, want it absolute", f.setConfig.Value)
			}
		})
	}
}

func TestEnvAddNeverShowsASecret(t *testing.T) {
	const secret = "hunter2-very-secret"
	add := []string{"env", "add", "local", "--url", "http://localhost:8080"}
	tests := []struct {
		name  string
		args  []string
		stdin string
		save  error
		exit  int
	}{
		{name: "stored from stdin", args: []string{"--token", "keyring:api", "--set-secret"}, stdin: secret + "\r\n"},
		{name: "literal token", args: []string{"--token", secret}, exit: 2},
		{name: "literal password", args: []string{"--username", "u", "--password", secret}, exit: 2},
		{name: "literal value", args: []string{"--header", "X", "--value", "key:" + secret}, exit: 2},
		{name: "value given to a switch", args: []string{"--set-secret=" + secret}, exit: 2},
		{name: "unknown shorthand", args: []string{"-p" + secret}, exit: 2},
		{name: "empty secret", args: []string{"--token", "keyring:api", "--set-secret"}, exit: 2},
		{name: "error that repeats it", args: []string{"--token", "keyring:api", "--set-secret"}, stdin: secret,
			save: app.Error{Code: app.CodeInvalidInput, Message: "bad " + secret}, exit: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake()
			f.saveErr = tt.save
			got := f.do(t, invocation{args: append(append([]string{}, add...), tt.args...), stdin: tt.stdin})
			if got.code != tt.exit || strings.Contains(got.stdout+got.stderr, secret) {
				t.Fatalf("%+v", got)
			}
			if tt.exit == 0 && (len(f.secrets) != 1 || f.secrets[0] != (app.SetSecretRequest{Name: "api", Value: secret}) ||
				f.environment.Auth.Type != "bearer" || f.environment.Auth.Token != "keyring:api") {
				t.Errorf("secrets %d, environment %+v", len(f.secrets), f.environment)
			}
			if tt.exit != 0 && len(f.secrets) != 0 {
				t.Error("a secret was stored")
			}
		})
	}
}

func TestEnvAuthInference(t *testing.T) {
	tests := []struct {
		auth app.AuthView
		want string
	}{
		{app.AuthView{}, "none"},
		{app.AuthView{Token: "env:T"}, "bearer"},
		{app.AuthView{Username: "u"}, "basic"},
		{app.AuthView{Header: "X"}, "api_key"},
	}
	for _, tt := range tests {
		if got := inferAuth(tt.auth); got != tt.want {
			t.Errorf("%+v: %s", tt.auth, got)
		}
	}
}
