package config

import (
	"errors"
	"strings"
	"testing"
)

func TestSecretsResolve(t *testing.T) {
	keys := &MemoryKeyring{}
	if err := keys.Set("api/token", "fake-keyring-value"); err != nil {
		t.Fatal(err)
	}
	secrets := Secrets{Keyring: keys, LookupEnv: func(name string) (string, bool) {
		value, ok := map[string]string{"TOKEN": "fake-env-value", "EMPTY": ""}[name]
		return value, ok
	}}
	tests := []struct {
		reference, want string
		wantErr         error
		fails           bool
	}{
		{reference: "env:TOKEN", want: "fake-env-value"},
		{reference: "keyring:api/token", want: "fake-keyring-value"},
		{reference: "env:EMPTY", wantErr: ErrSecretNotFound, fails: true},
		{reference: "env:MISSING", wantErr: ErrSecretNotFound, fails: true},
		{reference: "keyring:missing", wantErr: ErrSecretNotFound, fails: true},
		{reference: "literal-fake-value", fails: true},
	}
	for _, tt := range tests {
		t.Run(tt.reference, func(t *testing.T) {
			got, err := secrets.Resolve(tt.reference)
			if got != tt.want || (err != nil) != tt.fails || (tt.wantErr != nil && !errors.Is(err, tt.wantErr)) {
				t.Fatalf("got %q, %v", got, err)
			}
			if err != nil && strings.Contains(err.Error(), "literal-fake") {
				t.Fatal("the error repeats a literal secret")
			}
		})
	}
	if err := keys.Delete("api/token"); err != nil {
		t.Fatal(err)
	}
	if _, err := keys.Get("api/token"); !errors.Is(err, ErrSecretNotFound) {
		t.Fatalf("got %v", err)
	}
}
