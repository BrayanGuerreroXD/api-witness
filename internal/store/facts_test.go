package store

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const op = "POST /api/users"

// sources is one file, every symbol of which covers the whole file.
type sources struct {
	text     string
	onLookup func()
}

func (s sources) Lines(_ string, start, end int) (string, bool) {
	lines := strings.Split(s.text, "\n")
	if start < 1 || end > len(lines) || end < start {
		return "", false
	}
	return strings.Join(lines[start-1:end], "\n"), true
}

func (s sources) Symbol(string, string) []knowledge.Snippet {
	if s.onLookup != nil {
		s.onLookup()
	}
	return []knowledge.Snippet{{StartLine: 1, EndLine: strings.Count(s.text, "\n") + 1, Text: s.text}}
}

func ref(line int, text string) knowledge.SourceRef {
	return knowledge.SourceRef{Path: "A.java", StartLine: line, EndLine: line, Symbol: "A", Hash: knowledge.HashSnippet(text)}
}

func outcomeFact(status int, e knowledge.Evidence) knowledge.Fact {
	v := knowledge.Value{Condition: knowledge.ConditionConflict, Status: status}
	return knowledge.Fact{ID: knowledge.FactID(knowledge.KindOutcome, op, "", v), Kind: knowledge.KindOutcome,
		Operation: op, Value: v, Evidence: []knowledge.Evidence{e}}
}

func declared(status, line int, text string) knowledge.Fact {
	source := ref(line, text)
	return outcomeFact(status, knowledge.Evidence{Type: knowledge.EvidenceSource, Source: &source})
}

func traced(id string, status int, text string) (Trace, knowledge.Fact) {
	return Trace{ID: id, GapID: "gap-1", CreatedAt: time.Unix(1, 0).UTC(), Document: []byte(`{"a":1}`)},
		outcomeFact(status, knowledge.Evidence{Type: knowledge.EvidenceTrace, Trace: &knowledge.TraceRef{
			ID: id, Agent: "fake", Model: "none", Citations: []knowledge.SourceRef{ref(1, text)}}})
}

func openTest(t *testing.T) *DB {
	t.Helper()
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func save(t *testing.T, db *DB, text string, facts ...knowledge.Fact) {
	t.Helper()
	a := Analysis{Extraction: knowledge.Extraction{Facts: facts}}
	if err := db.SaveExtraction(context.Background(), a, sources{text: text}); err != nil {
		t.Fatal(err)
	}
}

func allFacts(t *testing.T, db *DB) []knowledge.Fact {
	t.Helper()
	facts, _, err := db.Facts(context.Background(), FactFilter{})
	if err != nil {
		t.Fatal(err)
	}
	return facts
}

func TestAC_KM_6_SavedExtractionReloadsIdentical(t *testing.T) {
	ctx, db := context.Background(), openTest(t)
	yes := true
	fact := declared(409, 3, "x")
	fact.Value.Required, fact.Value.Args, fact.Value.Enum = &yes, map[string]string{"max": "1"}, []string{"b", "a"}
	fact.Observation = &knowledge.Observation{Result: knowledge.ResultConfirmed, RunID: "r", StepID: "s",
		Environment: "local", At: time.Unix(5, 7).UTC(), ObservedStatus: 409}
	gap := knowledge.Gap{ID: "gap-1", Reason: knowledge.GapDynamicRoute, Operation: op, Symbol: "A",
		Message: "m", Source: ref(2, "y"), Candidates: []knowledge.SourceRef{ref(3, "z")}, Blocks: []string{fact.ID}}
	twin := gap
	twin.Source = ref(9, "y")
	a := Analysis{
		Extraction: knowledge.Extraction{
			Frameworks: []knowledge.Framework{{Name: "f", Version: "1", Evidence: ref(1, "v")}},
			Facts:      []knowledge.Fact{fact}, Gaps: []knowledge.Gap{twin, gap},
		},
		Files: []File{{Path: "A.java", Hash: "h", Language: "java", Size: 3}},
	}
	if err := db.SaveExtraction(ctx, a, sources{}); err != nil {
		t.Fatal(err)
	}
	if got := allFacts(t, db); !reflect.DeepEqual(got, a.Extraction.Facts) {
		t.Errorf("facts differ: %+v", got)
	}
	frameworks, err := db.Frameworks(ctx)
	if err != nil || !reflect.DeepEqual(frameworks, a.Extraction.Frameworks) {
		t.Errorf("frameworks: %+v %v", frameworks, err)
	}
	gaps, total, err := db.Gaps(ctx, GapFilter{Operation: op, Reason: knowledge.GapDynamicRoute})
	twin.ID = "gap-1-2"
	if err != nil || total != 2 || !reflect.DeepEqual(gaps, []knowledge.Gap{gap, twin}) {
		t.Errorf("gaps: %+v %v", gaps, err)
	}
	if got, err := db.Gap(ctx, "gap-1"); err != nil || !reflect.DeepEqual(got, gap) {
		t.Errorf("gap: %+v %v", got, err)
	}
	for hash, want := range map[string]bool{"h": true, "other": false} {
		got, err := db.Unchanged(ctx, []File{{Path: "A.java", Hash: hash}})
		if err != nil || got != want {
			t.Errorf("unchanged(%s) = %v %v", hash, got, err)
		}
	}
	if changes, err := db.ChangesSince(ctx, 0); err != nil || len(changes) != 1 || changes[0].Topic != TopicKnowledge {
		t.Errorf("changes: %+v %v", changes, err)
	}
}

func TestFactsFilterAndPaging(t *testing.T) {
	ctx, db := context.Background(), openTest(t)
	save(t, db, "x", declared(409, 1, "x"), declared(422, 1, "x"), declared(400, 1, "x"))
	got, total, err := db.Facts(ctx, FactFilter{Operation: op, Kind: knowledge.KindOutcome, Page: Page{Offset: 1, Limit: 1}})
	if err != nil || total != 3 || len(got) != 1 || got[0].Value.Status != 409 {
		t.Fatalf("%d %+v %v", total, got, err)
	}
	if _, total, err := db.Facts(ctx, FactFilter{Kind: knowledge.KindCall}); err != nil || total != 0 {
		t.Fatalf("%d %v", total, err)
	}
	if _, err := db.Fact(ctx, "none"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestSaveKeepsDifferingFactsWithOneID(t *testing.T) {
	db := openTest(t)
	yes, no := true, false
	field := func(required *bool) knowledge.Fact {
		f := declared(200, 1, "x")
		f.ID, f.Kind, f.Subject = "schema_field:A.name", knowledge.KindSchemaField, "A.name"
		f.Value = knowledge.Value{Required: required}
		return f
	}
	save(t, db, "x", field(&yes), field(&no), field(&yes))
	got := allFacts(t, db)
	if len(got) != 2 || got[0].ID == got[1].ID || len(got[0].Conflicts)+len(got[1].Conflicts) != 0 {
		t.Fatalf("%+v", got)
	}
}

func contracted(status int) knowledge.Fact {
	return outcomeFact(status, knowledge.Evidence{Type: knowledge.EvidenceContract,
		Contract: &knowledge.ContractRef{Path: "api.yaml", Pointer: "/paths", Hash: "h"}})
}

func TestAC_KM_4_DeclaredStaleContradictedAndConflicting(t *testing.T) {
	ctx, db := context.Background(), openTest(t)
	first, second := declared(409, 1, "a"), contracted(422)
	save(t, db, "a\nb", first, second)
	run := knowledge.Run{RunID: "r", StepID: "s", Operation: op, Environment: "local", At: time.Unix(9, 0).UTC()}
	if got, err := db.RecordObservation(ctx, knowledge.ConditionConflict, 500, run); len(got) != 2 || err != nil {
		t.Fatalf("observe: %v %v", got, err)
	}
	if got, err := db.RecordObservation(ctx, knowledge.ConditionSuccess, 500, run); len(got) != 0 || err != nil {
		t.Fatalf("other condition: %v %v", got, err)
	}
	if n, err := db.RefreshFreshness(ctx, sources{text: "changed\nb"}); n != 1 || err != nil {
		t.Fatalf("refresh: %d %v", n, err)
	}
	got, err := db.Fact(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Origin() != knowledge.OriginDeclared || !got.Stale || got.Observation == nil ||
		got.Observation.Result != knowledge.ResultContradicted || len(got.Conflicts) != 1 {
		t.Fatalf("%+v", got)
	}
	// A new analysis keeps the observation of a fact that still exists.
	save(t, db, "a\nb", first)
	if got, err = db.Fact(ctx, first.ID); err != nil || got.Stale || got.Observation == nil || len(got.Conflicts) != 0 {
		t.Fatalf("%+v %v", got, err)
	}
	save(t, db, "a\nb", second)
	var rows int
	if err := db.SQL().QueryRow(`SELECT count(*) FROM observations`).Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("observations = %d %v", rows, err)
	}
}

func TestAC_KM_7_LaterRunChangesOnlyWhatItShows(t *testing.T) {
	ctx, db := context.Background(), openTest(t)
	ok, created := declared(200, 1, "a"), declared(201, 2, "b")
	save(t, db, "a\nb", ok, created)
	steps := []struct {
		status      int
		ok, created knowledge.ObservationResult // empty: never observed
	}{
		{201, "", knowledge.ResultConfirmed},
		{500, knowledge.ResultContradicted, knowledge.ResultContradicted},
		{200, knowledge.ResultConfirmed, knowledge.ResultContradicted},
	}
	for i, step := range steps {
		run := knowledge.Run{RunID: "r", StepID: "s", Operation: op, Environment: "local", At: time.Unix(int64(i+1), 0).UTC()}
		if _, err := db.RecordObservation(ctx, knowledge.ConditionConflict, step.status, run); err != nil {
			t.Fatal(err)
		}
		for id, want := range map[string]knowledge.ObservationResult{ok.ID: step.ok, created.ID: step.created} {
			fact, err := db.Fact(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			var got knowledge.ObservationResult
			if fact.Observation != nil {
				got = fact.Observation.Result
			}
			if got != want {
				t.Errorf("after %d, %s: %q, want %q", step.status, id, got, want)
			}
		}
	}
}

func TestFailedOrCancelledSaveKeepsPreviousData(t *testing.T) {
	db := openTest(t)
	trace, conclusion := traced("t1", 418, "a")
	if err := db.SaveTrace(context.Background(), trace, conclusion); err != nil {
		t.Fatal(err)
	}
	save(t, db, "a", declared(409, 1, "a"))
	before := allFacts(t, db)

	invalid := declared(422, 1, "a")
	invalid.Evidence = nil
	cancelled, cancel := context.WithCancel(context.Background())
	tests := []struct {
		name   string
		ctx    context.Context
		facts  []knowledge.Fact
		lookup knowledge.SnippetLookup
	}{
		{"invalid fact", context.Background(), []knowledge.Fact{invalid}, sources{}},
		{"no lookup", context.Background(), nil, nil},
		{"cancelled while saving", cancelled, []knowledge.Fact{declared(500, 1, "a")}, sources{text: "a", onLookup: cancel}},
	}
	for _, tt := range tests {
		a := Analysis{Extraction: knowledge.Extraction{Facts: tt.facts}, Files: []File{{Path: "n", Hash: "h"}}}
		if err := db.SaveExtraction(tt.ctx, a, tt.lookup); err == nil {
			t.Errorf("%s: saved", tt.name)
		}
		if got := allFacts(t, db); !reflect.DeepEqual(got, before) {
			t.Errorf("%s: facts changed: %+v", tt.name, got)
		}
	}
}
