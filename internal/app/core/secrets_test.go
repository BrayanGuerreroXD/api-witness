package core

import (
	"context"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
)

func TestSetSecretFeedsKeyringReferences(t *testing.T) {
	const token = "keyring-token-value"
	f := newRunFixture(t, app.AuthView{Type: "bearer", Token: "keyring:api"})
	ctx := context.Background()
	wantCode(t, f.SetSecret(ctx, app.SetSecretRequest{Name: "two words", Value: token}), app.CodeInvalidInput)
	wantCode(t, f.SetSecret(ctx, app.SetSecretRequest{Name: "api"}), app.CodeInvalidInput)
	if err := f.SetSecret(ctx, app.SetSecretRequest{Name: "api", Value: token}); err != nil {
		t.Fatal(err)
	}
	view, err := f.Run(ctx, f.request(), nil)
	if err != nil || view.Run.State != runner.RunPassed {
		t.Fatalf("run: %+v %v", view.Run, err)
	}
	if strings.Contains(view.Run.Steps[0].Response.Body, token) {
		t.Error("the token is in the result")
	}
}

func TestAC_SE_3_SourceMaskKeepsLines(t *testing.T) {
	source := "class A {\n    // token eyJhbGciOiJ.eyJzdWIiOiIx.c2lnbmF0\n    password=hunter2-hunter2\n}\n" +
		"-----BEGIN PRIVATE KEY-----\nMIIabc\n-----END PRIVATE KEY-----"
	got := maskSource(source)
	for _, secret := range []string{"eyJhbGci", "hunter2", "MIIabc"} {
		if strings.Contains(got, secret) {
			t.Errorf("%q is left in %q", secret, got)
		}
	}
	if !strings.HasPrefix(got, "class A {\n    // token [masked]\n    password=") {
		t.Errorf("layout changed: %q", got)
	}
}
