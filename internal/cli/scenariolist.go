package cli

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

// scenarioList is the data of scenario list.
type scenarioList struct {
	Folder    app.ScenarioFolder    `json:"folder"`
	Scenarios []app.ScenarioSummary `json:"scenarios"`
	Total     int                   `json:"total"`
}

func (s *session) scenarioListCommand() *cobra.Command {
	var drafts bool
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List scenario files and the folder in use",
		Example: "  apiwitness scenario list\n  apiwitness scenario list --drafts",
		Args:    cobra.NoArgs,
		RunE: s.body(func(ctx context.Context, _ []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			folder, err := service.GetScenarioFolder(ctx, app.ProjectRequest{ProjectID: project.ID})
			if err != nil {
				return err
			}
			items, total, err := all(func(page app.PageRequest) (app.Page[app.ScenarioSummary], error) {
				return service.ListScenarios(ctx, app.ListScenariosRequest{
					ProjectID: project.ID, DraftsOnly: drafts, PageRequest: page,
				})
			})
			if err != nil {
				return err
			}
			data := scenarioList{Folder: folder, Scenarios: items, Total: total}
			return s.result(data, func(w io.Writer) {
				fmt.Fprintf(w, "Folder: %s (from %s)\n", clean(folder.Dir), clean(folder.Source))
				rows := [][]string{{"ID", "NAME", "STATUS", "FILE"}}
				for _, item := range data.Scenarios {
					rows = append(rows, []string{item.ID, item.Name, scenarioStatus(item), relative(folder.Dir, item.File)})
				}
				table(w, rows)
				fmt.Fprintln(w, count(data.Total, "scenario"))
			})
		}),
	}
	cmd.Flags().BoolVar(&drafts, "drafts", false, "only drafts")
	return cmd
}

// relative writes a file as seen from the folder, when it lies inside it.
func relative(dir, file string) string {
	if rel, err := filepath.Rel(dir, file); err == nil && filepath.IsLocal(rel) {
		return rel
	}
	return file
}

func scenarioStatus(item app.ScenarioSummary) string {
	switch {
	case item.Problem != "":
		return "Unreadable: " + item.Problem
	case item.Draft:
		return "Draft"
	case !item.Approved:
		return "Not approved"
	default:
		return "Ready"
	}
}
