package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

func (s *session) exportCommand() *cobra.Command {
	return group("export", "Export scenarios to other tools",
		"  apiwitness export postman create-user --out users.postman_collection.json",
		s.exportPostmanCommand())
}

func (s *session) exportPostmanCommand() *cobra.Command {
	var out, environment string
	var overwrite bool
	cmd := &cobra.Command{
		Use:   "postman <scenario>",
		Short: "Export a scenario as a Postman collection",
		Example: "  apiwitness export postman create-user --out users.json\n" +
			"  apiwitness export postman create-user --env local --overwrite",
		Args: cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			request := app.ExportRequest{
				ProjectID: project.ID, ScenarioID: args[0], Environment: environment, Overwrite: overwrite,
			}
			if out != "" {
				request.Out = s.abs(out)
			}
			result, err := service.ExportPostman(ctx, request)
			if err != nil {
				return err
			}
			return s.result(result, func(w io.Writer) {
				for _, file := range result.Files {
					fmt.Fprintf(w, "Wrote %s\n", clean(file))
				}
				for _, note := range result.Unsupported {
					fmt.Fprintf(w, "Not exported: %s %s: %s\n", clean(note.StepID), clean(note.Feature), clean(note.Message))
				}
			})
		}),
	}
	cmd.Flags().StringVar(&out, "out", "", "file to write (default: the export folder)")
	cmd.Flags().StringVar(&environment, "env", "", "environment to export with the collection")
	cmd.Flags().BoolVar(&overwrite, "overwrite", false, "replace an existing file")
	return cmd
}
