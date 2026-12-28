package cli

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/spf13/cobra"
)

// stopGrace is how long a second interrupt waits for the run to end.
const stopGrace = 10 * time.Second

func (s *session) runCommand() *cobra.Command {
	var environment string
	var yes bool
	cmd := &cobra.Command{
		Use:     "run <scenario> --env <name>",
		Short:   "Run a scenario against an environment",
		Example: "  apiwitness run create-user --env local\n  apiwitness run create-user --env ci --yes --json",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			if environment == "" {
				return invalid("--env is required", "apiwitness env list shows the environments")
			}
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			plan, err := service.PlanRun(ctx, app.PlanRunRequest{
				ProjectID: project.ID, ScenarioID: args[0], Environment: environment,
			})
			if err != nil {
				return err
			}
			if err := s.confirm(plan, yes); err != nil {
				return err
			}
			request := app.RunRequest{
				ProjectID: project.ID, ScenarioID: args[0], Environment: environment,
				ScenarioHash: plan.ScenarioHash, Unattended: yes,
			}
			view, err := s.execute(ctx, service, project.ID, func(ctx context.Context, progress app.ProgressFunc) (app.RunView, error) {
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
	cmd.Flags().StringVar(&environment, "env", "", "environment to run against (required)")
	cmd.Flags().BoolVar(&yes, "yes", false, "run without asking; the environment must allow unattended runs")
	return cmd
}

// confirm shows the plan and gets the permission to run it (CL-4).
func (s *session) confirm(plan app.RunPlan, yes bool) error {
	if !s.json || (!yes && s.opts.Interactive) {
		printPlan(s.opts.Err, plan)
	}
	switch {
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
