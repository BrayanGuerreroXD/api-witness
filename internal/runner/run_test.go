package runner

import (
	"context"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

type panicResolver struct{ testResolver }

func (panicResolver) Resolve(any) (any, error) { panic("broken") }

func TestAC_RN_1_EveryStateIsProduced(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	api := server(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/slow":
			<-release
		case "/text":
			respond(w, 200, "not json")
		default:
			respond(w, 200, `{"id":1}`)
		}
	})
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	refused := "http://" + closed.Addr().String()
	_ = closed.Close()

	tests := []struct {
		state StepState
		base  string
		steps string
		setup func(*Input)
	}{
		{state: StatePassed, steps: `[{"id":"a","operation":"GET /ok","assert":[{"status":200}]}]`},
		{state: StateAssertionFailed, steps: `[{"id":"a","operation":"GET /ok","assert":[{"status":201}]}]`},
		{state: StateUnreachable, base: refused, steps: `[{"id":"a","operation":"GET /ok"}]`},
		{state: StateTimeout, steps: `[{"id":"a","operation":"GET /slow"}]`},
		{state: StateBlocked, base: "http://10.0.0.1", steps: `[{"id":"a","operation":"GET /ok"}]`},
		{state: StateInvalidResponse, steps: `[{"id":"a","operation":"GET /text","assert":[{"body":"id","exists":true}]}]`},
		{state: StateSkipped, steps: `[{"id":"a","operation":"GET /ok/{id}","request":{"path":{"id":"{{gone}}"}}}]`},
		{state: StateRunnerError, steps: `[{"id":"a","operation":"GET /ok","request":{"body":"x"}}]`,
			setup: func(in *Input) { in.Resolver = panicResolver{} }},
	}
	covered := []StepState{StateCancelled}
	for _, tt := range tests {
		t.Run(string(tt.state), func(t *testing.T) {
			base := tt.base
			if base == "" {
				base = api.URL
			}
			in := input(t, base, tt.steps)
			if tt.setup != nil {
				tt.setup(&in)
			}
			got := run(t, Options{Timeout: 3 * time.Second}, in).Steps[0]
			if got.State != tt.state {
				t.Fatalf("state = %s (%s), want %s", got.State, got.Message, tt.state)
			}
		})
		covered = append(covered, tt.state)
	}
	t.Run("cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		got, err := New(Options{}).Run(ctx, input(t, api.URL, `[{"id":"a","operation":"GET /ok"}]`))
		if err != nil || got.State != RunCancelled || got.Steps[0].State != StateCancelled {
			t.Fatalf("got %+v, %v", got, err)
		}
	})
	for _, state := range StepStates() {
		if !slices.Contains(covered, state) {
			t.Errorf("no test produces %s", state)
		}
	}
}

func TestAC_RN_7_CancelStopsTheRequestAndRunsAlwaysSteps(t *testing.T) {
	const list = `[
		{"id":"slow","operation":"GET /slow"},
		{"id":"next","operation":"GET /ok"},
		{"id":"clean","operation":"DELETE /clean","always":true},
		{"id":"clean-again","operation":"DELETE /ok","always":true}]`
	for _, forced := range []bool{false, true} {
		t.Run(map[bool]string{false: "once", true: "twice"}[forced], func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			force := make(chan struct{})
			release := make(chan struct{})
			defer close(release)
			api := server(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/slow":
					cancel()
					<-release
				case "/clean":
					if forced {
						close(force)
						<-release
					}
				}
				respond(w, 200, `{}`)
			})
			in := input(t, api.URL, list)
			in.Force = force
			got, err := New(Options{}).Run(ctx, in)
			if err != nil {
				t.Fatal(err)
			}
			want := []StepState{StateCancelled, StateCancelled, StatePassed, StatePassed}
			if forced {
				want = []StepState{StateCancelled, StateCancelled, StateCancelled, StateCancelled}
			}
			for i, step := range got.Steps {
				if step.State != want[i] {
					t.Errorf("step %s = %s, want %s", step.StepID, step.State, want[i])
				}
			}
			if got.State != RunCancelled {
				t.Errorf("run = %s", got.State)
			}
		})
	}
}

func TestExtractionFeedsLaterStepsAndObservations(t *testing.T) {
	var deleted string
	api := server(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			deleted = r.URL.EscapedPath()
		}
		respond(w, 201, `{"id":9007199254740993,"tags":[{"name":"a/b"}]}`)
	})
	var seen []StepObservation
	var progress []StepState
	options := Options{
		Observe: func(_ context.Context, o StepObservation) error { seen = append(seen, o); return nil },
		OnStep:  func(_ string, s StepState) { progress = append(progress, s) },
	}
	got := run(t, options, input(t, api.URL+"/base/", `[
		{"id":"create","operation":"POST /users","condition":"success","request":{"body":{"n":1}},
		 "extract":{"userId":"body.id","tag":"body.tags[0].name"},
		 "assert":[{"status":200,"evidence":"outcome:POST /users:success:200"}]},
		{"id":"next","operation":"GET /users"},
		{"id":"delete","operation":"DELETE /users/{id}/{tag}","always":true,
		 "request":{"path":{"id":"{{userId}}","tag":"{{tag}}"}}}]`))

	if deleted != "/base/users/9007199254740993/a%2Fb" {
		t.Errorf("deleted %q", deleted)
	}
	if want := []StepState{StateAssertionFailed, StateSkipped, StatePassed}; !slices.Equal(progress, want) {
		t.Errorf("progress = %v", progress)
	}
	if got.State != RunFailed || len(seen) != 2 || seen[0].Status != 201 || seen[0].RunID != got.ID ||
		len(seen[0].Assertions) != 1 || seen[0].Assertions[0].Passed || seen[0].Condition != knowledge.ConditionSuccess {
		t.Errorf("run %s, observations %+v", got.State, seen)
	}
}

func TestDiagnosisNamesLabelAndEvidence(t *testing.T) {
	api := server(t, func(w http.ResponseWriter, _ *http.Request) { respond(w, 200, `{}`) })
	tests := []struct {
		label knowledge.Label
		want  string
	}{
		{knowledge.LabelNeedsReview, "The guess was wrong"},
		{knowledge.LabelDeclared, "The API does not do what its code says"},
	}
	for _, tt := range tests {
		got := run(t, Options{Annotator: fixedAnnotator{tt.label}},
			input(t, api.URL, `[{"id":"a","operation":"GET /x","assert":[{"status":409}]}]`)).Steps[0]
		for _, part := range []string{"expected 409, received 200", tt.want, "src/Users.java:10-12", string(tt.label)} {
			if !strings.Contains(got.Message, part) {
				t.Errorf("message %q lacks %q", got.Message, part)
			}
		}
	}
}

func TestLimitsCutTheBody(t *testing.T) {
	api := server(t, func(w http.ResponseWriter, _ *http.Request) { respond(w, 200, strings.Repeat("a", 100)) })
	got := run(t, Options{MaxBody: 10}, input(t, api.URL,
		`[{"id":"a","operation":"GET /x","assert":[{"status":200},{"body":"id","exists":false}]}]`)).Steps[0]
	if got.State != StateInvalidResponse || !got.Response.Truncated || got.Response.Body != strings.Repeat("a", 10) {
		t.Fatalf("got %s %+v", got.State, got.Response)
	}
}

func TestInvalidInputSendsNothing(t *testing.T) {
	api := server(t, func(http.ResponseWriter, *http.Request) { t.Error("a request was sent") })
	in := input(t, api.URL, `[{"id":"a","operation":"GET /x"}]`)
	in.Environment.Auth.Type, in.Environment.Auth.Token = "bearer", "env:APIWITNESS_TEST_UNSET"
	if got, err := New(Options{}).Run(context.Background(), in); err == nil || got.ID != "" {
		t.Fatalf("got %+v, %v", got, err)
	}
	for _, request := range []scenario.Request{
		{Headers: map[string]string{"Host": "example.test"}},
		{Headers: map[string]string{"Proxy-Authorization": "x"}},
		{Headers: map[string]string{"X-A": "a\r\nHost: b"}},
		{Path: map[string]any{"id": ".."}},
	} {
		in := input(t, api.URL, `[{"id":"a","operation":"GET /x/{id}"}]`)
		if request.Path == nil {
			request.Path = map[string]any{"id": 1}
		}
		in.Scenario.Steps[0].Request = request
		if got := run(t, Options{}, in).Steps[0]; got.State != StateBlocked {
			t.Errorf("%+v: state = %s", request, got.State)
		}
	}
}

func TestAMissingValueFailsTheRunUnlessItIsCleanup(t *testing.T) {
	var requests atomic.Int32
	api := server(t, func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		respond(w, 200, `{}`)
	})
	tests := []struct {
		name, steps string
		state       RunState
		want        []StepState
		sent        int32
	}{
		{
			name: "first step lacks an environment variable",
			steps: `[{"id":"a","operation":"GET /a","request":{"query":{"k":"{{env.key}}"}}},
				{"id":"b","operation":"GET /b"}]`,
			state: RunFailed, want: []StepState{StateSkipped, StateSkipped}, sent: 0,
		},
		{
			name: "cleanup still runs",
			steps: `[{"id":"a","operation":"GET /a/{id}"},
				{"id":"b","operation":"GET /b","always":true}]`,
			state: RunFailed, want: []StepState{StateSkipped, StatePassed}, sent: 1,
		},
		{
			name: "cleanup has nothing to clean",
			steps: `[{"id":"a","operation":"GET /a"},
				{"id":"b","operation":"DELETE /a/{id}","always":true,"request":{"path":{"id":"{{gone}}"}}}]`,
			state: RunPassed, want: []StepState{StatePassed, StateSkipped}, sent: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests.Store(0)
			got := run(t, Options{}, input(t, api.URL, tt.steps))
			var states []StepState
			for _, step := range got.Steps {
				states = append(states, step.State)
			}
			if got.State != tt.state || !slices.Equal(states, tt.want) || requests.Load() != tt.sent {
				t.Fatalf("run %s, steps %v, %d requests", got.State, states, requests.Load())
			}
		})
	}
}
