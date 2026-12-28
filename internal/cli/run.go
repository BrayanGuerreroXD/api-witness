package cli

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

// stopGrace is how long a second interrupt waits for the run to end.
const stopGrace = 10 * time.Second

func (s *session) runCommand() *cobra.Command {
	var environment string
	var yes bool
	var alone fileFlags
	cmd := &cobra.Command{
		Use:   "run <scenario> --env <name> | run --file <path> --url <address>",
		Short: "Run a scenario against an environment",
		Long: "Run a scenario of the project against one of its environments, or, with --file,\n" +
			"a scenario file against an address without the sources: nothing is registered or\n" +
			"stored, only this machine is reachable and a person must confirm the run.",
		Example: "  apiwitness run create-user --env local\n  apiwitness run create-user --env ci --yes --json\n" +
			"  apiwitness run --file create-user.scenario.yaml --url http://localhost:8080 --token env:API_TOKEN",
		Args: cobra.MaximumNArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			target, err := s.fileTarget(alone, args, environment)
			if err != nil {
				return err
			}
			var service app.Service
			var project app.ProjectSummary
			var planRequest app.PlanRunRequest
			if target != nil {
				if service, err = s.open(); err != nil {
					return err
				}
				planRequest.Standalone = target
			} else {
				if service, project, err = s.resolve(ctx); err != nil {
					return err
				}
				planRequest = app.PlanRunRequest{ProjectID: project.ID, ScenarioID: args[0], Environment: environment}
			}
			plan, err := service.PlanRun(ctx, planRequest)
			if err != nil {
				return err
			}
			if err := s.confirm(plan, yes, target != nil); err != nil {
				return err
			}
			request := app.RunRequest{
				ProjectID: planRequest.ProjectID, ScenarioID: planRequest.ScenarioID,
				Environment: planRequest.Environment, Standalone: planRequest.Standalone,
				ScenarioHash: plan.ScenarioHash, Unattended: yes,
			}
			view, err := s.execute(ctx, service, planRequest.ProjectID, func(ctx context.Context, progress app.ProgressFunc) (app.RunView, error) {
				return service.Run(ctx, request, progress)
			})
			if view.Run == nil {
				if err == nil {
					err = app.Error{Code: app.CodeInternal, Message: "the run returned no result"}
				}
				return err
			}
			if printErr := s.printRun(view); printErr != nil {
				return printErr
			}
			if err != nil {
				return err
			}
			return status(runExitCode(*view.Run))
		}),
	}
	cmd.Flags().StringVar(&environment, "env", "", "environment of the project to run against")
	cmd.Flags().StringVar(&alone.file, "file", "", "run this scenario file without a project")
	cmd.Flags().StringVar(&alone.url, "url", "", "with --file, the base address of the API")
	cmd.Flags().StringVar(&alone.token, "token", "", "with --file, env:NAME of a bearer token")
	cmd.Flags().StringArrayVar(&alone.vars, "var", nil, "with --file, name=value for {{env.name}} (repeatable)")
	// A flag error repeats what was typed, which may be a secret.
	cmd.SetFlagErrorFunc(func(*cobra.Command, error) error {
		return invalid("invalid flags for run", "see apiwitness run --help; secrets are never flag values")
	})
	cmd.Flags().BoolVar(&yes, "yes", false, "run without asking; the environment must allow unattended runs")
	return cmd
}

// fileFlags describe a run of a file that belongs to no project.
type fileFlags struct {
	file, url, token string
	vars             []string
}

// fileTarget checks which of the two forms of run was asked for. It returns nil
// for a scenario of a project.
func (s *session) fileTarget(f fileFlags, args []string, environment string) (*app.FileTarget, error) {
	if f.file == "" {
		switch {
		case f.url != "" || f.token != "" || len(f.vars) > 0:
			return nil, invalid("--url, --token and --var apply only with --file", "see apiwitness run --help")
		case len(args) != 1:
			return nil, invalid("name the scenario to run", "apiwitness scenario list shows them")
		case environment == "":
			return nil, invalid("--env is required", "apiwitness env list shows the environments")
		}
		return nil, nil
	}
	switch {
	case len(args) > 0 || environment != "" || s.project != "":
		return nil, invalid("--file takes no scenario name, --env or --project", "see apiwitness run --help")
	case f.url == "":
		return nil, invalid("--url is required with --file", "for example --url http://localhost:8080")
	}
	vars, err := parseVars(f.vars)
	if err != nil {
		return nil, err
	}
	return &app.FileTarget{File: s.abs(f.file), BaseURL: f.url, Vars: vars, Token: f.token}, nil
}

// confirm shows the plan and gets the permission to run it (CL-4).
func (s *session) confirm(plan app.RunPlan, yes bool, alone bool) error {
	if !s.json || (!yes && s.opts.Interactive) {
		printPlan(s.opts.Err, plan)
	}
	switch {
	case alone && (yes || !s.opts.Interactive):
		return app.Error{
			Code:    app.CodeBlockedByPolicy,
			Message: "a run of a file needs a person to confirm it on a terminal",
			Hint:    "run without --yes on a terminal",
		}
	case yes && !plan.AllowUnattended:
		return app.Error{
			Code:    app.CodeBlockedByPolicy,
			Message: "environment " + plan.Environment + " does not allow unattended runs",
			Hint:    "run without --yes on a terminal, or set allow_unattended for the environment",
		}
	case yes:
		return nil
	case !s.opts.Interactive:
		return invalid("the run needs a confirmation and there is no terminal",
			"pass --yes for an environment that allows unattended runs")
	}
	answer, err := s.ask("Run these requests? [y/N] ")
	if err != nil {
		return err
	}
	if answer != "y" && answer != "yes" {
		return app.Error{Code: app.CodeCancelled, Message: "the run was not confirmed; nothing was sent"}
	}
	return nil
}

// execute runs what start starts. The first interrupt cancels and lets the cleanup
// steps run; the second stops them too.
func (s *session) execute(ctx context.Context, service app.Service, projectID string,
	start func(context.Context, app.ProgressFunc) (app.RunView, error),
) (app.RunView, error) {
	signals := s.opts.Signals
	if signals == nil {
		channel := make(chan os.Signal, 3)
		signal.Notify(channel, os.Interrupt)
		defer signal.Stop(channel)
		signals = channel
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var mu sync.Mutex
	runID := ""
	type outcome struct {
		view app.RunView
		err  error
	}
	done := make(chan outcome, 1)
	go func() {
		view, err := start(runCtx, func(event app.Progress) {
			mu.Lock()
			if event.ID != "" {
				runID = event.ID
			}
			mu.Unlock()
			s.progress(event)
		})
		done <- outcome{view, err}
	}()

	// stop asks the service to cancel; it reports false when it could not.
	stop := func() bool {
		mu.Lock()
		id := runID
		mu.Unlock()
		if id == "" {
			return false
		}
		return service.CancelRun(context.WithoutCancel(ctx), app.GetRunRequest{ProjectID: projectID, RunID: id}) == nil
	}
	interrupts, byContext := 0, false
	var expired <-chan time.Time
	abandoned := app.Error{Code: app.CodeCancelled, Message: "stopped before the run ended"}
	for {
		select {
		case result := <-done:
			return result.view, result.err
		case <-expired:
			return app.RunView{}, abandoned
		case <-signals:
			interrupts++
			switch interrupts {
			case 1:
				s.progress(app.Progress{Stage: "cancelling; cleanup steps still run. Press Ctrl+C again to stop"})
				if !stop() {
					byContext = true
					cancel()
				}
			case 2:
				s.progress(app.Progress{Stage: "stopping"})
				if stop() && byContext {
					stop()
				}
				cancel()
				expired = time.After(stopGrace)
			default:
				return app.RunView{}, abandoned
			}
		}
	}
}
