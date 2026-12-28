package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

// operationList is the data of ops.
type operationList struct {
	Operations []app.OperationSummary `json:"operations"`
	Total      int                    `json:"total"`
	Gaps       int                    `json:"gaps"` // of the whole project
}

func (s *session) opsCommand() *cobra.Command {
	var filter string
	cmd := &cobra.Command{
		Use:     "ops",
		Short:   "List operations",
		Example: "  apiwitness ops\n  apiwitness ops --filter users --json",
		Args:    cobra.NoArgs,
		RunE: s.body(func(ctx context.Context, _ []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			items, total, err := all(func(page app.PageRequest) (app.Page[app.OperationSummary], error) {
				return service.ListOperations(ctx, app.ListOperationsRequest{
					ProjectID: project.ID, Filter: filter, PageRequest: page,
				})
			})
			if err != nil {
				return err
			}
			view, err := service.GetProject(ctx, app.ProjectRequest{ProjectID: project.ID})
			if err != nil {
				return err
			}
			data := operationList{Operations: items, Total: total, Gaps: view.Gaps}
			return s.result(data, func(w io.Writer) {
				rows := [][]string{{"METHOD", "PATH", "HANDLER", "FACTS", "GAPS", "STALE"}}
				for _, o := range data.Operations {
					rows = append(rows, []string{o.Method, o.Path, o.Handler,
						strconv.Itoa(o.Facts), strconv.Itoa(o.Gaps), strconv.Itoa(o.StaleFacts)})
				}
				table(w, rows)
				fmt.Fprintf(w, "%s, %s in the project\n", count(data.Total, "operation"), count(data.Gaps, "gap"))
			})
		}),
	}
	cmd.Flags().StringVar(&filter, "filter", "", "text to match against method and path")
	return cmd
}
