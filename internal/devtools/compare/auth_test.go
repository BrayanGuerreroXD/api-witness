package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const subscription = `{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty","subscriptionType":"team","email":"a@b.co"}`

func TestTheGateAllowsASubscriptionOnly(t *testing.T) {
	helper := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(helper, []byte(`{"apiKeyHelper":"get-key"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	inEnv := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(inEnv, []byte(`{"env":{"CLAUDE_CODE_USE_BEDROCK":"1"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	broken := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(broken, []byte(`{`), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, status string
		env, files   []string
		allowed      bool
	}{
		{"subscription", subscription, []string{"PATH=x", "ANTHROPIC_API_KEY="}, nil, true},
		{"official address", subscription, []string{"ANTHROPIC_BASE_URL=https://api.anthropic.com"}, nil, true},
		{"api key", subscription, []string{"ANTHROPIC_API_KEY=k"}, nil, false},
		{"token", subscription, []string{"anthropic_auth_token=k"}, nil, false},
		{"other address", subscription, []string{"ANTHROPIC_BASE_URL=https://gateway.example"}, nil, false},
		{"bedrock", subscription, []string{"CLAUDE_CODE_USE_BEDROCK=1"}, nil, false},
		{"vertex", subscription, []string{"CLAUDE_CODE_USE_VERTEX=1"}, nil, false},
		{"foundry", subscription, []string{"ANTHROPIC_FOUNDRY_API_KEY=k"}, nil, false},
		{"key helper", subscription, nil, []string{helper}, false},
		{"provider in settings", subscription, nil, []string{inEnv}, false},
		{"unreadable settings", subscription, nil, []string{broken}, false},
		{"signed out", `{"loggedIn":false}`, nil, nil, false},
		{"console key", strings.Replace(subscription, "claude.ai", "api_key", 1), nil, nil, false},
		{"third party", strings.Replace(subscription, "firstParty", "bedrock", 1), nil, nil, false},
		{"key source", strings.Replace(subscription, `"email"`, `"apiKeySource":"ANTHROPIC_API_KEY","email"`, 1), nil, nil, false},
		{"no subscription", strings.Replace(subscription, `"team"`, `""`, 1), nil, nil, false},
		{"not json", "?", nil, nil, false},
	}
	for _, tt := range tests {
		asked := false
		g := gate{env: tt.env, files: tt.files, status: func(context.Context, string, []string) ([]byte, error) {
			asked = true
			return []byte(tt.status), nil
		}}
		err := g.check(context.Background())
		if (err == nil) != tt.allowed {
			t.Errorf("%s: %v", tt.name, err)
		}
		if tt.allowed && !asked {
			t.Errorf("%s: the sign-in was not asked", tt.name)
		}
		if err != nil && strings.Contains(err.Error(), "a@b.co") {
			t.Errorf("%s: the error holds personal data", tt.name)
		}
	}
}
