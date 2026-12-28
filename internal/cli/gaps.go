package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

// gapList is the data of gaps.
type gapList struct {
	Gaps       []app.GapView `json:"gaps"`
	Total      int           `json:"total"`
	Operations int           `json:"operations"` // of the whole project
}

func (s *session) gapsCommand() *cobra.Command {
	var operation, reason string
	cmd := &cobra.Command{
		Use:     "gaps",
		Short:   "List what could not be resolved",
		Example: "  apiwitness gaps\n  apiwitness gaps --operation \"POST /api/users\" --reason dynamic_route",
		Args:    cobra.NoArgs,
		RunE: s.body(func(ctx context.Context, _ []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			items, total, err := all(func(page app.PageRequest) (app.Page[app.GapView], error) {
				return service.ListGaps(ctx, app.ListGapsRequest{
					ProjectID: project.ID, Operation: operation, Reason: app.GapReason(reason), PageRequest: page,
				})
			})
			if err != nil {
				return err
			}
			view, err := service.GetProject(ctx, app.ProjectRequest{ProjectID: project.ID})
			if err != nil {
				return err
			}
			data := gapList{Gaps: items, Total: total, Operations: view.Operations}
			return s.result(data, func(w io.Writer) {
				for _, gap := range data.Gaps {
					printGap(w, gap)
				}
				fmt.Fprintf(w, "%s, %s in the project\n", count(data.Total, "gap"), count(data.Operations, "operation"))
			})
		}),
	}
	cmd.Flags().StringVar(&operation, "operation", "", "only the gaps of this operation")
	cmd.Flags().StringVar(&reason, "reason", "", "only the gaps with this reason code")
	return cmd
}

func printGap(w io.Writer, gap app.GapView) {
	fmt.Fprintf(w, "  %s  %s  %s\n", clean(gap.ID), clean(string(gap.Reason)), clean(gap.Operation))
	fmt.Fprintf(w, "      %s\n", clean(gap.Message))
	if at := location(gap.Source); at != "" {
		fmt.Fprintf(w, "      at: %s\n", clean(at))
	}
	for _, candidate := range gap.Candidates {
		fmt.Fprintf(w, "      candidate: %s\n", clean(location(candidate)))
	}
}
