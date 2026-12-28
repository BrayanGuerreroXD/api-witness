package agents

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

const subscribed = `{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty",` +
	`"subscriptionType":"team","email":"someone@example.com"}`

func clearBilled(t *testing.T) {
	t.Helper()
	for _, name := range append(slices.Clone(billedNames), baseURLName) {
		t.Setenv(name, "")
	}
}

func TestClaudeBilling(t *testing.T) {
	tests := []struct {
		name   string
		answer string
		err    error
		key    string // a variable that is set
		allow  bool
		want   bool
		reason string
	}{
		{name: "subscription", answer: subscribed, want: true},
		{name: "key is not passed", answer: subscribed, key: "ANTHROPIC_API_KEY", want: true},
		{name: "key is passed when allowed", answer: subscribed, key: "ANTHROPIC_API_KEY", allow: true,
			reason: "ANTHROPIC_API_KEY"},
		{name: "gateway when allowed", answer: subscribed, key: baseURLName, allow: true, reason: baseURLName},
		{name: "allowed without a key", answer: subscribed, allow: true, want: true},
		{name: "signed out", answer: `{"loggedIn":false}`, reason: "not signed in"},
		{name: "console", answer: `{"loggedIn":true,"authMethod":"console","apiProvider":"firstParty"}`,
			reason: `"console"`},
		{name: "cloud", answer: `{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"bedrock"}`,
			reason: "bedrock"},
		{name: "key helper", answer: strings.Replace(subscribed, `"email"`, `"apiKeySource":"apiKeyHelper","email"`, 1),
			reason: "API key"},
		{name: "no subscription", answer: `{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty"}`,
			reason: "no subscription"},
		{name: "unreadable", answer: "Logged in", reason: "cannot be told"},
		{name: "old version", err: errors.New("unknown command"), reason: "cannot be told"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearBilled(t)
			if tt.key != "" {
				t.Setenv(tt.key, "sk-never-shown")
			}
			var env []string
			claude := Claude{AuthStatus: func(_ context.Context, _ string, e []string) ([]byte, error) {
				env = e
				return []byte(tt.answer), tt.err
			}}
			got := claude.Billing(t.Context(), Status{Path: "claude"}, tt.allow)
			if got.Subscription != tt.want || !strings.Contains(got.Reason, tt.reason) {
				t.Errorf("got %+v", got)
			}
			if strings.Contains(got.Reason, "sk-never-shown") || strings.Contains(got.Reason, "example.com") {
				t.Errorf("reason tells too much: %s", got.Reason)
			}
			if !tt.allow && slices.ContainsFunc(env, func(v string) bool { return strings.HasSuffix(v, "=sk-never-shown") }) {
				t.Error("the key was passed to claude auth status")
			}
		})
	}
}

func TestClaudeIsStartedWithoutKeysUnlessAllowed(t *testing.T) {
	clearBilled(t)
	for _, name := range billedNames {
		t.Setenv(name, "v")
	}
	for _, allow := range []bool{false, true} {
		j := job(t)
		j.AllowAPI = allow
		command, err := Claude{}.Command(t.Context(), Status{Path: "claude"}, j)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range billedNames {
			if slices.Contains(command.Env, name+"=v") != allow {
				t.Errorf("allow %v: %s passed %v", allow, name, !allow)
			}
		}
	}
}

func TestOpenCodeBillingCannotBeTold(t *testing.T) {
	for _, allow := range []bool{false, true} {
		if got := (OpenCode{}).Billing(t.Context(), Status{}, allow); got.Subscription || got.Reason == "" {
			t.Errorf("got %+v", got)
		}
	}
}
