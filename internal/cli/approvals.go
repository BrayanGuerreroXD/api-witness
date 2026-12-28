package cli

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

// runRequest is a run request as list and show print it: without the code,
// which only approve shows.
type runRequest struct {
	ID          string      `json:"id"`
	State       string      `json:"state"`
	RequestedBy string      `json:"requested_by"`
	CreatedAt   time.Time   `json:"created_at"`
	ExpiresAt   time.Time   `json:"expires_at"`
	Plan        app.RunPlan `json:"plan"`
}

// requestList is the data of approvals list.
type requestList struct {
	Requests []runRequest `json:"requests"`
	Total    int          `json:"total"`
}

func withoutCode(a app.ApprovalView) runRequest {
	return runRequest{
		ID: a.ID, State: a.State, RequestedBy: a.RequestedBy,
		CreatedAt: a.CreatedAt, ExpiresAt: a.ExpiresAt, Plan: a.Plan,
	}
}

func (s *session) approvalsCommand() *cobra.Command {
	return group("approvals", "Decide the run requests of agents",
		"  apiwitness approvals list\n  apiwitness approvals approve request-abc",
		s.approvalsListCommand(), s.approvalsShowCommand(), s.approvalsApproveCommand(), s.approvalsRejectCommand())
}

// needTerminal refuses to approve where no person can answer (CL-15).
func (s *session) needTerminal() error {
	if s.opts.Interactive {
		return nil
	}
	return app.Error{
		Code: app.CodeBlockedByPolicy, Message: "approving needs an interactive terminal",
		Hint: "run this command yourself in a terminal, without pipes",
	}
}

func listRequests(ctx context.Context, service app.Service, projectID, state string) ([]app.ApprovalView, error) {
	items, _, err := all(func(page app.PageRequest) (app.Page[app.ApprovalView], error) {
		return service.ListApprovals(ctx, app.ListApprovalsRequest{ProjectID: projectID, State: state, PageRequest: page})
	})
	return items, err
}

// request resolves the project and finds one of its run requests.
func (s *session) request(ctx context.Context, id string) (app.Service, app.ProjectSummary, app.ApprovalView, error) {
	var found app.ApprovalView
	service, project, err := s.resolve(ctx)
	if err != nil {
		return nil, project, found, err
	}
	items, err := listRequests(ctx, service, project.ID, "")
	if err != nil {
		return nil, project, found, err
	}
	for _, item := range items {
		if item.ID == id {
			return service, project, item, nil
		}
	}
	return nil, project, found, app.Error{
		Code: app.CodeNotFound, Message: "no run request has the id " + id,
		Hint: "apiwitness approvals list shows the requests",
	}
}

// printRequest writes everything a person decides on: the scenario, the
// target, every request and the unproven assertions (CL-14).
func printRequest(ctx context.Context, w io.Writer, service app.Service, projectID string, a app.ApprovalView) {
	plan := a.Plan
	fmt.Fprintf(w, "Request:     %s (%s)\nAsked by:    %s\nExpires:     %s\n", clean(a.ID), clean(a.State),
		clean(a.RequestedBy), a.ExpiresAt.Local().Format(time.DateTime))
	printPlan(w, plan)
	fmt.Fprintln(w, "Details (variables unresolved; the authentication of the environment is added):")
	for i, request := range plan.Requests {
		fmt.Fprintf(w, "  %d. %s %s\n", i+1, clean(request.Method), clean(request.URL))
		for _, name := range slices.Sorted(maps.Keys(request.Headers)) {
			fmt.Fprintf(w, "     %s: %s\n", clean(name), clean(strings.Join(request.Headers[name], ", ")))
		}
		if request.Body != "" {
			fmt.Fprintf(w, "     body: %s\n", clean(request.Body))
		}
	}
	view, err := service.GetScenario(ctx, app.ScenarioRequest{ProjectID: projectID, ScenarioID: plan.ScenarioID})
	switch {
	case err != nil || view.Hash != plan.ScenarioHash:
		fmt.Fprintln(w, "The scenario file changed or is gone since the request: it cannot be approved.")
	default:
		fmt.Fprintf(w, "Scenario file %s:\n%s\n", clean(view.File), cleanBlock(view.YAML))
	}
}

func (s *session) approvalsListCommand() *cobra.Command {
	var state string
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List run requests, newest first",
		Example: "  apiwitness approvals list --state pending",
		Args:    cobra.NoArgs,
		RunE: s.body(func(ctx context.Context, _ []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			items, err := listRequests(ctx, service, project.ID, state)
			if err != nil {
				return err
			}
			data := requestList{Requests: []runRequest{}, Total: len(items)}
			for _, item := range items {
				data.Requests = append(data.Requests, withoutCode(item))
			}
			return s.result(data, func(w io.Writer) {
				rows := [][]string{{"ID", "STATE", "SCENARIO", "ENVIRONMENT", "ASKED BY"}}
				for _, item := range data.Requests {
					rows = append(rows, []string{item.ID, item.State, item.Plan.ScenarioID, item.Plan.Environment, item.RequestedBy})
				}
				table(w, rows)
				fmt.Fprintln(w, count(data.Total, "request"))
			})
		}),
	}
	cmd.Flags().StringVar(&state, "state", "", "only pending, running, finished, rejected or expired")
	return cmd
}

func (s *session) approvalsShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "show <request>",
		Short:   "Show what a run request would send",
		Example: "  apiwitness approvals show request-abc",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, found, err := s.request(ctx, args[0])
			if err != nil {
				return err
			}
			return s.result(withoutCode(found), func(w io.Writer) {
				printRequest(ctx, w, service, project.ID, found)
			})
		}),
	}
}

func (s *session) approvalsApproveCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "approve <request>",
		Short:   "Approve a run request by typing its code, and run it",
		Long:    "Shows what will be sent and a short code. Typing the code on an interactive\nterminal approves and performs one run. The code cannot be given as a flag or piped.",
		Example: "  apiwitness approvals approve request-abc",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			if err := s.needTerminal(); err != nil {
				return err
			}
			service, project, found, err := s.request(ctx, args[0])
			if err != nil {
				return err
			}
			decision := app.DecisionRequest{ProjectID: project.ID, ApprovalID: found.ID}
			if found.State == app.StatusPending {
				printRequest(ctx, s.opts.Err, service, project.ID, found)
				typed, err := s.ask("Type " + clean(found.Code) + " to approve and send these requests: ")
				if err != nil {
					return err
				}
				if !strings.EqualFold(typed, found.Code) {
					return app.Error{Code: app.CodeCancelled, Message: "the code was not typed; nothing was sent"}
				}
				decision.Code = typed
			}
			// A request that is not pending is refused by the service.
			view, err := s.execute(ctx, service, project.ID,
				func(ctx context.Context, progress app.ProgressFunc) (app.RunView, error) {
					return service.ApproveRun(ctx, decision, progress)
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
}

func (s *session) approvalsRejectCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "reject <request>",
		Short:   "Reject a run request",
		Example: "  apiwitness approvals reject request-abc",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			decision := app.DecisionRequest{ProjectID: project.ID, ApprovalID: args[0]}
			if err := service.RejectRun(ctx, decision); err != nil {
				return err
			}
			return s.result(decision, func(w io.Writer) { fmt.Fprintf(w, "Rejected %s\n", clean(args[0])) })
		}),
	}
}
