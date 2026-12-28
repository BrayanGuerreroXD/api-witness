package core

import (
	"context"
	"crypto/rand"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/redact"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

// runnable is a scenario that may run against an environment.
type runnable struct {
	w      workspace
	file   scenario.File
	report scenario.Report
	env    config.Environment
}

// runnable reads and validates what a run needs. Nothing is sent.
func (s *Service) runnable(ctx context.Context, projectID, scenarioID, environment string) (runnable, error) {
	var none runnable
	p, db, err := s.open(ctx, projectID)
	if err != nil {
		return none, err
	}
	// Labels must not claim more than the source still says.
	if err := s.refresh(ctx, p, db); err != nil {
		return none, err
	}
	env, ok := p.cfg.Environments[environment]
	if !ok {
		return none, notFound("no environment is called "+environment, environmentsHint)
	}
	w, err := s.workspace(ctx, projectID)
	if err != nil {
		return none, err
	}
	file, report, err := w.valid(ctx, scenarioID)
	if err != nil {
		return none, err
	}
	for _, issue := range file.Document.CheckEnvironment(environment, declaredNames(env)) {
		return none, failure(app.CodeValidationFailed, fmt.Sprintf("line %d: %s", issue.Line, issue.Message),
			"declare it in the environment under Settings, or with apiwitness env add --var name=value")
	}
	return runnable{w: w, file: file, report: report, env: env}, nil
}

// declaredNames are the variables an environment declares.
func declaredNames(env config.Environment) []string { return slices.Collect(maps.Keys(env.Vars)) }

// valid reads a scenario and refuses one with validation errors.
func (w workspace) valid(ctx context.Context, id string) (scenario.File, scenario.Report, error) {
	var report scenario.Report
	file, err := w.find(ctx, id)
	if err != nil {
		return file, report, err
	}
	const hint = "the scenario in the app, or apiwitness scenario validate, shows every problem"
	if file.Problem != nil || file.Document == nil {
		return file, report, failure(app.CodeValidationFailed, fmt.Sprintf("the file cannot be read: %v", file.Problem), hint)
	}
	report = file.Document.Validate(w.facts)
	for _, issue := range report.Issues {
		if issue.Severity == scenario.SeverityError {
			return file, report, failure(app.CodeValidationFailed,
				fmt.Sprintf("line %d: %s", issue.Line, issue.Message), hint)
		}
	}
	return file, report, nil
}

// PlanRun returns what a run would send, without sending anything.
func (s *Service) PlanRun(ctx context.Context, req app.PlanRunRequest) (app.RunPlan, error) {
	var r runnable
	var err error
	note := ""
	if req.Standalone != nil {
		req.Environment, note = standaloneName, uncheckedNote
		r, err = s.standalone(ctx, *req.Standalone)
	} else {
		r, err = s.runnable(ctx, req.ProjectID, req.ScenarioID, req.Environment)
	}
	if err != nil {
		return app.RunPlan{}, err
	}
	plan := planOf(r, req.Environment)
	plan.Note = note
	return plan, nil
}

// planOf is what a run of r in an environment would send.
func planOf(r runnable, environment string) app.RunPlan {
	sc := r.file.Document.Scenario
	plan := app.RunPlan{
		ScenarioID: sc.ID, ScenarioName: sc.Name, ScenarioHash: r.file.Hash,
		Environment: environment, BaseURL: redact.New().URL(r.env.BaseURL),
		AllowUnattended: r.env.AllowUnattended,
		Requests:        planned(r.env.BaseURL, sc),
	}
	for _, label := range reportView(r.report).Labels {
		if label.Label == knowledge.LabelNeedsReview {
			plan.Unproven = append(plan.Unproven, label)
		}
	}
	return plan
}

// annotator gives the runner the labels of the validation.
type annotator struct {
	labels map[string][]knowledge.Label // by step id, in assertion order
	facts  scenario.FactSource
}

func newAnnotator(report scenario.Report, facts scenario.FactSource) annotator {
	a := annotator{labels: map[string][]knowledge.Label{}, facts: facts}
	for _, l := range report.Labels {
		a.labels[l.StepID] = append(a.labels[l.StepID], l.Label)
	}
	return a
}

// Annotate implements runner.Annotator.
func (a annotator) Annotate(step scenario.Step, index int) (knowledge.Label, []knowledge.Evidence) {
	labels := a.labels[step.ID]
	if index >= len(labels) || labels[index] == knowledge.LabelNeedsReview {
		return knowledge.LabelNeedsReview, nil
	}
	f, _ := a.facts.Fact(step.Assert[index].Evidence)
	return labels[index], f.Evidence
}

// Run executes a scenario on an explicit user action. The first progress event
// carries the run id, which CancelRun takes.
func (s *Service) Run(ctx context.Context, req app.RunRequest, progress app.ProgressFunc) (app.RunView, error) {
	return s.run(ctx, req, progress, nil)
}

// run is Run with a last check, when claim is set, on what is about to be sent.
func (s *Service) run(ctx context.Context, req app.RunRequest, progress app.ProgressFunc,
	claim func(runnable) error,
) (app.RunView, error) {
	var none app.RunView
	var r runnable
	var err error
	note := ""
	if req.Standalone != nil {
		req.ProjectID, req.Environment, note = "", standaloneName, uncheckedNote
		r, err = s.standalone(ctx, *req.Standalone)
	} else {
		r, err = s.runnable(ctx, req.ProjectID, req.ScenarioID, req.Environment)
	}
	if err != nil {
		return none, err
	}
	if req.ScenarioHash != "" && req.ScenarioHash != r.file.Hash {
		return none, failure(app.CodeConflict, "the scenario changed since the run was planned",
			"look at the plan again")
	}
	if req.Unattended && !r.env.AllowUnattended {
		return none, failure(app.CodeBlockedByPolicy,
			"environment "+req.Environment+" does not allow unattended runs",
			"confirm the run on a terminal, or set allow_unattended for the environment")
	}
	if claim != nil {
		if err := claim(r); err != nil {
			return none, err
		}
	}
	sc := r.file.Document.Scenario
	// Only the variables the environment declares are reachable: the process
	// environment is read only through a reference the user wrote there.
	secrets := config.Secrets{Keyring: s.opts.Keyring, LookupEnv: s.lookupEnv}
	values, err := runner.Variables(r.env, secrets, scenario.EnvNames(sc))
	if err != nil {
		return none, invalid(err.Error(), "check the variables of the environment")
	}
	resolver := scenario.NewResolver(values, s.opts.Now, rand.Reader)
	if err := resolver.Define(sc.Vars); err != nil {
		return none, invalid(err.Error(), "give the variable a value in the environment")
	}
	id := runner.NewRunID(s.opts.Now())
	runCtx, active, done := s.track(ctx, req.ProjectID, id)
	defer done()
	report := func(p app.Progress) {
		if progress != nil {
			p.ID, p.Total = id, len(sc.Steps)
			progress(p)
		}
	}
	report(app.Progress{Stage: "starting", Message: redact.New().URL(r.env.BaseURL)})

	options := runner.Options{Lookup: s.opts.Lookup, Dial: s.opts.Dial, Now: s.opts.Now,
		Annotator: newAnnotator(r.report, r.w.facts)}
	// A run of a file alone belongs to no project: nothing about it is kept.
	if req.Standalone == nil {
		if err := s.record(&options, r.w.db.DB); err != nil {
			return none, err
		}
	}
	steps := 0
	options.OnStep = func(stepID string, state runner.StepState) {
		steps++
		report(app.Progress{Stage: "step", Message: strings.TrimSpace(stepID + " " + string(state)), Done: steps})
	}
	out, err := runner.New(options).Run(runCtx, runner.Input{
		RunID: id, Scenario: sc, ScenarioHash: r.file.Hash,
		EnvironmentName: req.Environment, Environment: r.env,
		Secrets:  secrets,
		Resolver: resolver, Force: active.force,
	})
	if out.ID == "" {
		// Nothing was sent: the environment or a secret is wrong.
		if err == nil {
			err = fmt.Errorf("the run returned no result")
		}
		return none, invalid(err.Error(), "check the environment and the secrets it refers to")
	}
	return app.RunView{Status: app.StatusFinished, Run: &out, Note: note}, wrap(err)
}

// record makes a run keep its history and what it observed.
func (s *Service) record(options *runner.Options, db *store.DB) error {
	cfg, err := s.config()
	if err != nil {
		return err
	}
	options.History = runner.NewHistory(db, cfg.History)
	options.Observe = func(ctx context.Context, o runner.StepObservation) error {
		condition := o.Condition
		if condition == "" {
			condition = knowledge.ConditionSuccess
		}
		_, err := db.RecordObservation(ctx, condition, o.Status, knowledge.Run{
			RunID: o.RunID, StepID: o.StepID, Operation: o.Operation, Environment: o.Environment, At: o.At,
		})
		return err
	}
	return nil
}

// lookupEnv reads a variable of the environment for a secret reference.
func (s *Service) lookupEnv(name string) (string, bool) {
	value := s.opts.Getenv(name)
	return value, value != ""
}
