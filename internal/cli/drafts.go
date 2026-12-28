package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

// draftList is the data of drafts list.
type draftList struct {
	Scenarios []app.ScenarioSummary `json:"scenarios"`
	Total     int                   `json:"total"`
}

func (s *session) draftsCommand() *cobra.Command {
	return group("drafts", "Review the scenarios agents wrote",
		"  apiwitness drafts list\n  apiwitness drafts approve create-user",
		s.draftsListCommand(), s.draftsShowCommand(), s.draftsApproveCommand(), s.draftsRejectCommand())
}

func (s *session) draftsListCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List drafts and agent scenarios that need approval",
		Example: "  apiwitness drafts list",
		Args:    cobra.NoArgs,
		RunE: s.body(func(ctx context.Context, _ []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			items, _, err := all(func(page app.PageRequest) (app.Page[app.ScenarioSummary], error) {
				return service.ListScenarios(ctx, app.ListScenariosRequest{ProjectID: project.ID, PageRequest: page})
			})
			if err != nil {
				return err
			}
			data := draftList{Scenarios: []app.ScenarioSummary{}}
			for _, item := range items {
				if item.Draft || (!item.Approved && item.Problem == "") {
					data.Scenarios = append(data.Scenarios, item)
				}
			}
			data.Total = len(data.Scenarios)
			return s.result(data, func(w io.Writer) {
				rows := [][]string{{"ID", "NAME", "STATUS", "WRITTEN BY"}}
				for _, item := range data.Scenarios {
					rows = append(rows, []string{item.ID, item.Name, scenarioStatus(item), item.CreatedBy})
				}
				table(w, rows)
				fmt.Fprintln(w, count(data.Total, "draft"))
			})
		}),
	}
}

// waiting reads the scenario that waits for approval: the draft, or else the
// file that changed since it was approved.
func waiting(ctx context.Context, service app.Service, projectID, id string) (app.ScenarioView, error) {
	request := app.ScenarioRequest{ProjectID: projectID, ScenarioID: id, Draft: true}
	view, err := service.GetScenario(ctx, request)
	if !errors.Is(err, app.Error{Code: app.CodeNotFound}) {
		return view, err
	}
	request.Draft = false
	view, err = service.GetScenario(ctx, request)
	if err == nil && view.Approved {
		err = app.Error{
			Code: app.CodeNotFound, Message: "no draft has the id " + id,
			Hint: "apiwitness drafts list shows what waits for approval",
		}
	}
	return view, err
}

// printDraft writes a scenario as a person reads it before approving. Its text
// was written by an agent, so it is cleaned.
func printDraft(w io.Writer, view app.ScenarioView) {
	fmt.Fprintf(w, "Scenario:   %s (%s)\n", clean(view.ID), scenarioStatus(view.ScenarioSummary))
	fmt.Fprintf(w, "Written by: %s\n", clean(view.CreatedBy))
	fmt.Fprintf(w, "File:       %s\n\n", clean(view.File))
	fmt.Fprintln(w, cleanBlock(view.YAML))
	printIssues(w, view.Report)
	for _, label := range view.Report.Labels {
		fmt.Fprintf(w, "  [%s] step %s assertion %d\n",
			clean(string(label.Label)), clean(label.StepID), label.Index+1)
	}
}

func (s *session) draftsShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "show <scenario>",
		Short:   "Show a draft with its file text and labels",
		Example: "  apiwitness drafts show create-user",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			view, err := waiting(ctx, service, project.ID, args[0])
			if err != nil {
				return err
			}
			return s.result(view, func(w io.Writer) { printDraft(w, view) })
		}),
	}
}

func (s *session) draftsApproveCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "approve <scenario>",
		Short:   "Approve a draft after reading it, on a terminal",
		Example: "  apiwitness drafts approve create-user",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			if err := s.needTerminal(); err != nil {
				return err
			}
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			view, err := waiting(ctx, service, project.ID, args[0])
			if err != nil {
				return err
			}
			printDraft(s.opts.Err, view)
			answer, err := s.ask("Approve this scenario? [y/N] ")
			if err != nil {
				return err
			}
			if answer != "y" && answer != "yes" {
				return app.Error{Code: app.CodeCancelled, Message: "the draft was not approved"}
			}
			approved, err := service.ApproveDraft(ctx, app.ApproveDraftRequest{
				ProjectID: project.ID, ScenarioID: args[0], Hash: view.Hash,
			})
			if err != nil {
				return err
			}
			return s.result(approved, func(w io.Writer) {
				fmt.Fprintf(w, "Approved %s\nFile: %s\n", clean(approved.ID), clean(approved.File))
			})
		}),
	}
}

func (s *session) draftsRejectCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "reject <scenario>",
		Short:   "Delete a draft",
		Example: "  apiwitness drafts reject create-user",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			request := app.ScenarioRequest{ProjectID: project.ID, ScenarioID: args[0], Draft: true}
			if err := service.RejectDraft(ctx, request); err != nil {
				return err
			}
			return s.result(request, func(w io.Writer) { fmt.Fprintf(w, "Rejected %s\n", clean(args[0])) })
		}),
	}
}
