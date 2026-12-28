package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// stub answers the calls the tests make; the rest is not implemented.
type stub struct{ app.Unimplemented }

func (stub) Analyze(_ context.Context, req app.AnalyzeRequest, progress app.ProgressFunc) (app.ProjectView, error) {
	progress(app.Progress{Stage: "reading", Done: 1, Total: 2})
	return app.ProjectView{ProjectSummary: app.ProjectSummary{ID: req.Path}}, nil
}

func (stub) GetSource(_ context.Context, req app.SourceRequest) (app.SourceView, error) {
	return app.SourceView{Path: req.Path}, nil
}

func (stub) Changes(_ context.Context, req app.ChangesRequest) (app.ChangeSet, error) {
	return app.ChangeSet{LastID: req.SinceID + 1}, nil
}

func TestAnalyzeEmitsProgressUnderTheOperationID(t *testing.T) {
	var names []string
	var events []AnalyzeProgress
	projects := NewProjects(stub{}, func(name string, data any) {
		names = append(names, name)
		events = append(events, data.(AnalyzeProgress))
	}, func() (string, error) { return `C:\code`, nil })

	view, err := projects.Analyze(context.Background(), "op-1", app.AnalyzeRequest{Path: "users"})
	if err != nil || view.ID != "users" {
		t.Fatalf("view %+v, %v", view, err)
	}
	if len(events) != 1 || names[0] != AnalyzeProgressEvent ||
		events[0].OperationID != "op-1" || events[0].Progress.Stage != "reading" {
		t.Errorf("events %v %+v", names, events)
	}
	if folder, err := projects.ChooseFolder(); err != nil || folder != `C:\code` {
		t.Errorf("folder %q, %v", folder, err)
	}
}

func TestProgressDoesNotFloodTheWindow(t *testing.T) {
	clock := time.Unix(0, 0)
	var sent []app.Progress
	report := throttle(func(p app.Progress) { sent = append(sent, p) }, func() time.Time { return clock })

	report(app.Progress{Stage: "checking"})
	for done := 1; done <= 1000; done++ {
		clock = clock.Add(time.Millisecond)
		report(app.Progress{Stage: "reading", Done: done, Total: 1000})
	}
	report(app.Progress{Stage: "saving"})

	// Two stage changes, the last file, and about ten per second.
	if len(sent) > 14 || sent[len(sent)-2].Done != 1000 || sent[len(sent)-1].Stage != "saving" {
		t.Errorf("sent %d events: %+v", len(sent), sent)
	}
}

func TestBindingsPassCallsThrough(t *testing.T) {
	ctx := context.Background()
	view, err := NewKnowledge(stub{}).GetSource(ctx, app.SourceRequest{Path: "a.py"})
	if err != nil || view.Path != "a.py" {
		t.Errorf("source %+v, %v", view, err)
	}
	set, err := NewWatcher(stub{}).Changes(ctx, app.ChangesRequest{SinceID: 4})
	if err != nil || set.LastID != 5 {
		t.Errorf("changes %+v, %v", set, err)
	}
	_, err = NewKnowledge(stub{}).ListOperations(ctx, app.ListOperationsRequest{})
	if !errors.Is(err, app.Error{Code: app.CodeNotImplemented}) {
		t.Errorf("want not_implemented, got %v", err)
	}
}

func TestMarshalError(t *testing.T) {
	known := app.Error{Code: app.CodeNotFound, Message: "no such thing", Hint: "look again"}
	tests := []struct {
		name string
		err  error
		want app.Error
	}{
		{"app error", known, known},
		{"wrapped app error", fmt.Errorf("call: %w", known), known},
		{"other", errors.New("boom"), app.Error{Code: app.CodeInternal, Message: "boom"}},
		{"cancelled", context.Canceled, app.Error{Code: app.CodeCancelled, Message: "context canceled"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got app.Error
			if err := json.Unmarshal(MarshalError(tt.err), &got); err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
