package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/spf13/cobra"
)

func (s *session) doctorCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "doctor",
		Short:   "Check paths, database, agents and versions",
		Example: "  apiwitness doctor\n  apiwitness doctor --json",
		Args:    cobra.NoArgs,
		RunE: s.body(func(ctx context.Context, _ []string) error {
			service, err := s.open()
			if err != nil {
				return err
			}
			// Outside a project the diagnosis still runs.
			project, err := s.findProject(ctx, service)
			if err != nil && (s.project != "" || !errors.Is(err, app.Error{Code: app.CodeProjectNotFound})) {
				return err
			}
			report, err := service.Doctor(ctx, app.ProjectRequest{ProjectID: project.ID})
			if err != nil {
				return err
			}
			report.Checks = append([]app.DoctorCheck{}, report.Checks...)
			paint := s.painter()
			return s.result(report, func(w io.Writer) {
				fmt.Fprintf(w, "ApiWitness %s\n", clean(report.Version))
				for _, check := range report.Checks {
					mark := paint(green, "OK    ")
					if !check.OK {
						mark = paint(red, "FAILED")
					}
					fmt.Fprintf(w, "%s  %s  %s\n", mark, clean(check.Name), clean(check.Detail))
					if check.NextFix != "" {
						fmt.Fprintf(w, "        fix: %s\n", clean(check.NextFix))
					}
				}
			})
		}),
	}
}
