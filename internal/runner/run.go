package runner

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/redact"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// Defaults of the limits of a step (RN-9).
const (
	DefaultTimeout = 30 * time.Second
	DefaultMaxBody = 5 << 20
)

// Resolver replaces the variables of a scenario. One serves one run.
type Resolver interface {
	// Resolve returns value with its references replaced. It is called for
	// single values, so that a reference may keep the type of its variable.
	Resolve(value any) (any, error)
	// Set records a value extracted from a response.
	Set(name string, value any)
}

// SecretResolver turns a secret reference into its value. Its errors must not
// contain values.
type SecretResolver interface {
	Resolve(reference string) (string, error)
}

// Annotator gives the label and the evidence of an assertion. The runner never
// computes labels.
type Annotator interface {
	Annotate(step scenario.Step, index int) (knowledge.Label, []knowledge.Evidence)
}

// CitedAssertion is the result of an assertion that cites a fact.
type CitedAssertion struct {
	FactID string
	Passed bool
}

// StepObservation is what the answer to one step showed. The caller decides
// which facts it confirms or contradicts (KM-7).
type StepObservation struct {
	RunID       string
	StepID      string
	Environment string
	Operation   string
	Condition   knowledge.Condition
	Status      int
	At          time.Time
	Assertions  []CitedAssertion
}

// Options configure a Runner. Every field may be left empty.
type Options struct {
	Lookup    HostLookup
	Dial      DialFunc
	Annotator Annotator
	// Observe is called for every step that was answered, once the run ended.
	Observe func(context.Context, StepObservation) error
	// OnStep reports progress as each step ends.
	OnStep  func(stepID string, state StepState)
	History *History // nil stores nothing
	Timeout time.Duration
	MaxBody int64
	Now     func() time.Time
}

// Runner runs scenarios.
type Runner struct {
	options Options
}

// New returns a runner.
func New(options Options) *Runner {
	if options.Timeout <= 0 {
		options.Timeout = DefaultTimeout
	}
	if options.MaxBody <= 0 {
		options.MaxBody = DefaultMaxBody
	}
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Runner{options: options}
}

// Input is one run the user asked for.
type Input struct {
	// RunID names the run, so that a caller can cancel it while it runs;
	// empty means a new one from NewRunID.
	RunID           string
	Scenario        scenario.Scenario
	ScenarioHash    string
	EnvironmentName string
	Environment     config.Environment
	Secrets         SecretResolver // needed when the environment has auth
	Resolver        Resolver
	// Force is closed when the user cancels a second time: always steps then
	// stop too.
	Force <-chan struct{}
}

// execution is the state of one run.
type execution struct {
	runner   *Runner
	input    Input
	base     *url.URL
	auth     credentials
	redactor *redact.Redactor
	sender   sender
}

// Run executes the steps in order and returns the masked result. Cancelling
// ctx stops the current request and every step that is not marked always.
//
// An error with an empty Run means that nothing was sent. An error with a Run
// means that the steps ran and the result could not be kept or reported.
func (r *Runner) Run(ctx context.Context, input Input) (Run, error) {
	e, err := r.prepare(input)
	if err != nil {
		return Run{}, err
	}

	// cleanup outlives the first cancellation and ends with the second.
	cleanup, force := context.WithCancel(context.WithoutCancel(ctx))
	defer force()
	main, stop := context.WithCancel(ctx)
	defer stop()
	defer context.AfterFunc(cleanup, stop)()
	if input.Force != nil {
		go func() {
			select {
			case <-input.Force:
				force()
			case <-cleanup.Done():
			}
		}()
	}

	run := Run{
		ID:         input.RunID,
		ScenarioID: input.Scenario.ID, ScenarioHash: input.ScenarioHash,
		Environment: input.EnvironmentName, BaseURL: input.Environment.BaseURL,
		StartedAt: r.options.Now().UTC(),
	}
	if run.ID == "" {
		run.ID = NewRunID(r.options.Now())
	}
	var observations []StepObservation
	failed := false
	for _, step := range input.Scenario.Steps {
		result := StepResult{StepID: step.ID, Operation: step.Operation, Condition: step.Condition, Always: step.Always}
		stepContext := main
		if step.Always {
			stepContext = cleanup
			if isClosed(input.Force) {
				force()
			}
		}
		switch {
		case stepContext.Err() != nil:
			result.State, result.Message = StateCancelled, "the run was cancelled"
		case failed && !step.Always:
			result.State, result.Message = StateSkipped, "an earlier step failed"
		default:
			if observation := e.step(stepContext, step, &result); observation != nil {
				observation.RunID = run.ID
				observations = append(observations, *observation)
			}
			// A step that could not be sent for lack of a value fails the run,
			// unless it is cleanup, which may well have nothing to clean.
			failed = failed || (result.State == StateSkipped && !step.Always)
		}
		failed = failed || (result.State != StatePassed && result.State != StateSkipped)
		run.Steps = append(run.Steps, result)
		if r.options.OnStep != nil {
			r.options.OnStep(step.ID, result.State)
		}
	}

	switch {
	case ctx.Err() != nil || isClosed(input.Force):
		run.State = RunCancelled
	case failed:
		run.State = RunFailed
	default:
		run.State = RunPassed
	}
	run.FinishedAt = r.options.Now().UTC()
	return e.finish(context.WithoutCancel(ctx), run, observations)
}

// finish masks the run, then keeps and reports it.
func (e *execution) finish(ctx context.Context, run Run, observations []StepObservation) (Run, error) {
	run.BaseURL = e.redactor.URL(run.BaseURL)
	for i := range run.Steps {
		maskStep(e.redactor, &run.Steps[i])
	}
	var failures []error
	if history := e.runner.options.History; history != nil {
		failures = append(failures, history.save(ctx, run, e.runner.options.Now()))
	}
	if observe := e.runner.options.Observe; observe != nil {
		for _, observation := range observations {
			if err := observe(ctx, observation); err != nil {
				failures = append(failures, fmt.Errorf("record the observation of step %s: %w", observation.StepID, err))
			}
		}
	}
	return run, errors.Join(failures...)
}

func isClosed(signal <-chan struct{}) bool {
	select {
	case <-signal:
		return true
	default:
		return false
	}
}

// NewRunID returns a new run id that sorts by time.
func NewRunID(now time.Time) string {
	var random [6]byte
	_, _ = rand.Read(random[:]) // never fails
	return fmt.Sprintf("run-%s-%x", now.UTC().Format("20060102T150405"), random)
}
