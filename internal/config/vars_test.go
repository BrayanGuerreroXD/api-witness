package config

import (
	"strings"
	"testing"
)

func TestVariablesRefuseLiteralSecrets(t *testing.T) {
	tests := []struct {
		name, value string
		ok          bool
	}{
		{"tenant", "acme", true},
		{"api_version", "2", true},
		{"api_token", "env:API_TOKEN", true},
		{"password", "keyring:orders/password", true},
		{"password", "hunter2-hunter2", false},
		{"clientSecret", "hunter2-hunter2", false},
		{"note", "ghp_abcdefghijklmnopqrstuvwxyz", false},
		{"tenant", "env:not a name", false},
		{"2tenant", "acme", false},
		{"ten-ant", "acme", false},
	}
	for _, tt := range tests {
		e := Environment{BaseURL: "http://localhost:1", Vars: map[string]string{tt.name: tt.value}}
		err := e.Validate()
		if (err == nil) != tt.ok || err != nil && strings.Contains(err.Error(), tt.value) {
			t.Errorf("%s=%s: %v", tt.name, tt.value, err)
		}
	}
}
