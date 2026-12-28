package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

// maxScenarioFile bounds a scenario file read for validation.
const maxScenarioFile = 1 << 20

func (s *session) scenarioCommand() *cobra.Command {
	return group("scenario", "Work with scenario files",
		"  apiwitness scenario list\n  apiwitness scenario validate create-user",
		s.scenarioNewCommand(), s.scenarioValidateCommand(), s.scenarioListCommand())
}

func (s *session) scenarioNewCommand() *cobra.Command {
	var operations []string
	var printOnly bool
	cmd := &cobra.Command{
		Use:   "new <name>",
		Short: "Create a scenario file for some operations",
		Example: "  apiwitness scenario new \"Create user\" --op \"POST /api/users\"\n" +
			"  apiwitness scenario new \"Create user\" --print",
		Args: cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			view, err := service.NewScenario(ctx, app.NewScenarioRequest{
				ProjectID: project.ID, Name: args[0], Operations: operations,
			})
			if err != nil {
				return err
			}
			if !printOnly {
				content := app.ScenarioContent{YAML: view.YAML}
				if view.YAML == "" {
					content.Scenario = &view.Scenario
				}
				view, err = service.SaveScenario(ctx, app.SaveScenarioRequest{ProjectID: project.ID, ScenarioContent: content})
				if err != nil {
					return err
				}
			}
			return s.result(view, func(w io.Writer) {
				if printOnly {
					fmt.Fprint(w, cleanBlock(view.YAML))
					return
				}
				fmt.Fprintf(w, "Created %s\nFile: %s\n", clean(view.ID), clean(view.File))
				printIssues(w, view.Report)
			})
		}),
	}
	cmd.Flags().StringArrayVar(&operations, "op", nil, "operation to include; repeat for more")
	cmd.Flags().BoolVar(&printOnly, "print", false, "print the file without saving it")
	return cmd
}

func (s *session) scenarioValidateCommand() *cobra.Command {
	var file string
	cmd := &cobra.Command{
		Use:     "validate [scenario]",
		Short:   "Check a scenario and label its assertions",
		Example: "  apiwitness scenario validate create-user\n  apiwitness scenario validate --file draft.yaml",
		Args:    cobra.MaximumNArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			if (len(args) == 1) == (file != "") {
				return invalid("give a scenario id or --file, not both", "apiwitness scenario validate <scenario>")
			}
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			request := app.ValidateScenarioRequest{ProjectID: project.ID}
			if file == "" {
				request.ScenarioID = args[0]
			} else if request.YAML, err = readScenarioFile(s.abs(file)); err != nil {
				return err
			}
			report, err := service.ValidateScenario(ctx, request)
			if err != nil {
				return err
			}
			err = s.result(report, func(w io.Writer) {
				if report.Valid {
					fmt.Fprintln(w, "Valid")
				} else {
					fmt.Fprintln(w, "Not valid")
				}
				printIssues(w, report)
				for _, label := range report.Labels {
					fmt.Fprintf(w, "  [%s] step %s assertion %d\n",
						clean(string(label.Label)), clean(label.StepID), label.Index+1)
				}
			})
			if err == nil && !report.Valid {
				return status(ExitInvalid)
			}
			return err
		}),
	}
	cmd.Flags().StringVar(&file, "file", "", "check this file instead of a saved scenario")
	return cmd
}

func readScenarioFile(path string) (content string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", invalid("cannot open the scenario file: "+err.Error(), "check the --file path")
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", path, closeErr)
		}
	}()
	data, err := io.ReadAll(io.LimitReader(f, maxScenarioFile+1))
	if err != nil {
		return "", invalid("cannot read the scenario file: "+err.Error(), "check the --file path")
	}
	if len(data) == 0 || len(data) > maxScenarioFile {
		return "", invalid("the scenario file is empty or larger than 1 MiB", "check the --file path")
	}
	return string(data), nil
}

func printIssues(w io.Writer, report app.ValidationReport) {
	for _, issue := range report.Issues {
		where := issue.Path
		if issue.Line > 0 {
			where = fmt.Sprintf("line %d %s", issue.Line, where)
		}
		fmt.Fprintf(w, "  %s %s %s: %s\n", clean(issue.Severity), clean(issue.Code), clean(where), clean(issue.Message))
		if issue.Suggestion != "" {
			fmt.Fprintf(w, "      suggestion: %s\n", clean(issue.Suggestion))
		}
	}
}
