package core

import (
	"context"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

func TestEachEnvironmentKeepsItsLatestObservation(t *testing.T) {
	f := newRunFixture(t, app.AuthView{})
	ctx := context.Background()
	if _, err := f.SaveEnvironment(ctx, app.SaveEnvironmentRequest{
		ProjectID: f.id, Environment: app.EnvironmentView{Name: "other", BaseURL: f.url},
	}); err != nil {
		t.Fatal(err)
	}
	run := func(environment string, status int32) {
		t.Helper()
		f.status.Store(status)
		request := f.request()
		request.Environment = environment
		if _, err := f.Run(ctx, request, nil); err != nil {
			t.Fatal(err)
		}
	}
	run("local", 500)
	run("local", 201) // replaces the first one of the same environment
	run("other", 422)

	view, err := f.GetOperation(ctx, app.OperationRequest{ProjectID: f.id, Operation: operation})
	if err != nil {
		t.Fatal(err)
	}
	for _, outcome := range view.Outcomes {
		if outcome.Value.Status != 201 {
			continue
		}
		got := outcome.Observations
		if len(got) != 2 || got[0].Environment != "local" || got[0].Result != knowledge.ResultConfirmed ||
			got[1].Environment != "other" || got[1].Result != knowledge.ResultContradicted {
			t.Errorf("observations = %+v", got)
		}
		return
	}
	t.Error("no outcome 201")
}
