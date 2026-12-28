package store

import (
	"context"
	"reflect"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

func TestAC_KM_3_AcceptedTraceSurvivesReanalysisAndBecomesStale(t *testing.T) {
	ctx, db := context.Background(), openTest(t)
	trace, conclusion := traced("t1", 409, "throw")
	if err := db.SaveTrace(ctx, trace, conclusion); err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		name, text string
		stale      bool
		line       int
	}{
		{"unchanged", "throw", false, 1},
		{"moved", "// new\nthrow", false, 2},
		{"changed", "// new\nreturn", true, 2},
		{"restored", "throw", false, 1},
	}
	for _, step := range steps {
		save(t, db, step.text)
		got, err := db.Fact(ctx, conclusion.ID)
		if err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if got.Stale != step.stale || got.Origin() != knowledge.OriginAgentTraced ||
			got.Evidence[0].Trace.Citations[0].StartLine != step.line {
			t.Fatalf("%s: %+v %+v", step.name, got, got.Evidence[0].Trace)
		}
	}
	stored, err := db.Trace(ctx, "t1")
	if err != nil || !reflect.DeepEqual(stored, trace) {
		t.Fatalf("%+v %v", stored, err)
	}
}

func TestTraceMergesWithReaderFactAndNewTraceReplacesOutdatedOne(t *testing.T) {
	ctx, db := context.Background(), openTest(t)
	old, conclusion := traced("t1", 409, "throw")
	if err := db.SaveTrace(ctx, old, conclusion); err != nil {
		t.Fatal(err)
	}
	// The reader finds the same outcome: the trace evidence is added to it.
	save(t, db, "throw", declared(409, 1, "throw"))
	got := allFacts(t, db)
	if len(got) != 1 || got[0].Origin() != knowledge.OriginDeclared || len(got[0].Evidence) != 2 {
		t.Fatalf("%+v", got)
	}
	// The reader no longer finds it: only what the trace shows remains.
	save(t, db, "raise")
	got = allFacts(t, db)
	if len(got) != 1 || !got[0].Stale || got[0].Origin() != knowledge.OriginAgentTraced || len(got[0].Evidence) != 1 {
		t.Fatalf("%+v", got)
	}
	newer, again := traced("t2", 409, "raise")
	if err := db.SaveTrace(ctx, newer, again); err != nil {
		t.Fatal(err)
	}
	got = allFacts(t, db)
	if len(got) != 1 || got[0].Stale || got[0].Evidence[0].Trace.ID != "t2" {
		t.Fatalf("%+v", got)
	}
	if _, total, err := db.Traces(ctx, "gap-1", Page{}); err != nil || total != 2 {
		t.Fatalf("traces = %d %v", total, err)
	}
}

func TestDisagreeingTracesAreLinked(t *testing.T) {
	ctx, db := context.Background(), openTest(t)
	for id, status := range map[string]int{"t1": 409, "t2": 400} {
		trace, conclusion := traced(id, status, "x")
		if err := db.SaveTrace(ctx, trace, conclusion); err != nil {
			t.Fatal(err)
		}
	}
	got := allFacts(t, db)
	if len(got) != 2 || len(got[0].Conflicts) != 1 || len(got[1].Conflicts) != 1 {
		t.Fatalf("%+v", got)
	}
	bad, conclusion := traced("t3", 409, "x")
	bad.ID = "other"
	if err := db.SaveTrace(ctx, bad, conclusion); err == nil {
		t.Fatal("a trace without matching evidence was saved")
	}
}
