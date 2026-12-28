package runner

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

func TestHistoryKeepsTheLimits(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "runs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	history := NewHistory(db, config.History{Runs: 2, Days: 30})

	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	save := func(id, scenarioID string, age time.Duration) {
		t.Helper()
		run := Run{ID: id, ScenarioID: scenarioID, State: RunPassed, StartedAt: now.Add(-age)}
		if err := history.save(ctx, run, now); err != nil {
			t.Fatal(err)
		}
	}
	save("old", "b", 31*24*time.Hour)
	save("one", "a", 3*time.Second)
	save("two", "a", 2*time.Second)
	save("three", "a", time.Second+time.Millisecond)
	save("other", "b", time.Hour)

	runs, err := history.List(ctx, "", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, run := range runs {
		ids = append(ids, run.ID)
	}
	if len(ids) != 3 || ids[0] != "three" || ids[1] != "two" || ids[2] != "other" {
		t.Fatalf("kept %v", ids)
	}
	if _, err := history.Get(ctx, "one"); !errors.Is(err, ErrRunNotFound) {
		t.Fatalf("got %v", err)
	}
	if one, err := history.List(ctx, "a", 1, 1); err != nil || len(one) != 1 || one[0].ID != "two" {
		t.Fatalf("got %v, %v", one, err)
	}
	if err := history.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if runs, err := history.List(ctx, "", 0, 0); err != nil || len(runs) != 0 {
		t.Fatalf("got %v, %v", runs, err)
	}
	if changes, err := db.ChangesSince(ctx, 0); err != nil || len(changes) != 6 {
		t.Fatalf("changes %v, %v", changes, err)
	}
}
