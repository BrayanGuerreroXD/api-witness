package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/agents"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/fakeagent"
)

const signedInByKey = `{"loggedIn":true,"authMethod":"api_key","apiProvider":"firstParty"}`

func (f *shopFixture) setBilling(t *testing.T, value string) {
	t.Helper()
	_, err := f.SetConfig(context.Background(), app.SetConfigRequest{
		ProjectID: f.id, Key: "agents.billing", Value: value,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAnAgentThatWouldBillByUseIsNotLaunched(t *testing.T) {
	fake := fakeagent.Build(t)
	find := func(string) (string, error) { return fake, nil }
	f := newShop(t, Options{ServerPath: fake, Agents: []agents.Adapter{
		agents.Claude{LookPath: find}, agents.OpenCode{LookPath: find},
	}})
	ctx := context.Background()
	record := filepath.Join(t.TempDir(), "launch.json")
	t.Setenv(fakeagent.EnvRecord, record)
	t.Setenv(fakeagent.EnvAuth, signedInByKey)

	listed, err := f.ListAgents(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range listed {
		if !strings.Contains(a.Blocked, "subscription") || a.Billing != "" {
			t.Errorf("listed: %+v", a)
		}
		consent := app.ConsentRequest{ProjectID: f.id, Agent: a.Name}
		view, err := f.GetConsent(ctx, consent)
		if err != nil || view.Blocked == "" || view.Accepted {
			t.Errorf("consent: %+v %v", view, err)
		}
		_, err = f.AcceptConsent(ctx, consent)
		wantCode(t, err, app.CodeBlockedByPolicy)
		_, err = f.Investigate(ctx, app.InvestigateRequest{ProjectID: f.id, GapID: f.gap, Agent: a.Name}, nil)
		wantCode(t, err, app.CodeBlockedByPolicy)
	}
	if _, err := os.Stat(record); err == nil {
		t.Error("an agent ran")
	}
}

func TestConsentIsForTheBillingItShowed(t *testing.T) {
	fake := fakeagent.Build(t)
	claude := agents.Claude{LookPath: func(string) (string, error) { return fake, nil }}
	f := newShop(t, Options{ServerPath: fake, Agents: []agents.Adapter{claude}})
	ctx := context.Background()
	request := app.ConsentRequest{ProjectID: f.id, Agent: "claude"}
	expect := func(accepted bool, billing string) {
		t.Helper()
		view, err := f.GetConsent(ctx, request)
		if err != nil || view.Accepted != accepted || view.Billing != billing || view.Blocked != "" {
			t.Fatalf("consent: %+v %v; want %v, %q", view, err, accepted, billing)
		}
	}
	accept := func() {
		t.Helper()
		if _, err := f.AcceptConsent(ctx, request); err != nil {
			t.Fatal(err)
		}
	}

	expect(false, paidBySubscription)
	accept()
	expect(true, paidBySubscription)
	f.setBilling(t, "any") // changing the setting asks again
	expect(false, paidBySubscription)
	accept()
	// The sign-in changes under the same setting: the consent no longer counts.
	t.Setenv(fakeagent.EnvAuth, signedInByKey)
	expect(false, paidByUse)
	view, err := f.GetConsent(ctx, request)
	if err != nil || !strings.Contains(view.Notice, "billed by API use") {
		t.Errorf("notice: %q %v", view.Notice, err)
	}
	accept()
	expect(true, paidByUse)

	_, err = f.SetConfig(ctx, app.SetConfigRequest{ProjectID: f.id, Key: "agents.billing", Value: "free"})
	wantCode(t, err, app.CodeInvalidInput)
}
