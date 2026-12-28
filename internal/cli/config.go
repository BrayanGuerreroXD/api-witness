package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

// keyScenariosDir is the setting that moves scenario files (SC-7).
const keyScenariosDir = "scenarios-dir"

// configList is the data of config list.
type configList struct {
	Entries []app.ConfigEntry `json:"entries"`
}

func (s *session) configCommand() *cobra.Command {
	return group("config", "Read and change settings",
		"  apiwitness config list\n  apiwitness config set scenarios-dir ./scenarios --move",
		s.configGetCommand(), s.configSetCommand(), s.configListCommand())
}

func (s *session) configGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "get <key>",
		Short:   "Print one setting; --json also says where it comes from",
		Example: "  apiwitness config get scenarios-dir",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			entry, err := service.GetConfig(ctx, app.ConfigRequest{ProjectID: project.ID, Key: args[0]})
			if err != nil {
				return err
			}
			// Scripts read the value, so it is all that is printed.
			return s.result(entry, func(w io.Writer) { fmt.Fprintln(w, clean(entry.Value)) })
		}),
	}
}

func (s *session) configListCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List the settings and where they come from",
		Example: "  apiwitness config list --json",
		Args:    cobra.NoArgs,
		RunE: s.body(func(ctx context.Context, _ []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			entries, err := service.ListConfig(ctx, app.ProjectRequest{ProjectID: project.ID})
			if err != nil {
				return err
			}
			data := configList{Entries: append([]app.ConfigEntry{}, entries...)}
			return s.result(data, func(w io.Writer) { printConfig(w, data.Entries) })
		}),
	}
}

func (s *session) configSetCommand() *cobra.Command {
	var move, keep bool
	cmd := &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Change one setting",
		Example: "  apiwitness config set scenarios-dir ./scenarios --keep\n" +
			"  apiwitness config set scenarios-dir D:/scenarios --move",
		Args: cobra.ExactArgs(2),
		RunE: s.body(func(ctx context.Context, args []string) error {
			key, value := args[0], args[1]
			switch {
			case move && keep:
				return invalid("--move and --keep exclude each other", "give one of them")
			case (move || keep) && key != keyScenariosDir:
				return invalid("--move and --keep apply only to "+keyScenariosDir, "")
			}
			if strings.HasSuffix(key, "-dir") && value != "" {
				value = s.abs(value)
			}
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			request := app.SetConfigRequest{ProjectID: project.ID, Key: key, Value: value}
			switch {
			case move:
				request.Existing = app.FolderMove
			case keep:
				request.Existing = app.FolderKeep
			case key == keyScenariosDir:
				if request.Existing, err = s.folderChoice(ctx, service, project.ID, value); err != nil {
					return err
				}
			}
			entry, err := service.SetConfig(ctx, request)
			if err != nil {
				return err
			}
			return s.result(entry, func(w io.Writer) { printConfig(w, []app.ConfigEntry{entry}) })
		}),
	}
	cmd.Flags().BoolVar(&move, "move", false, "move the existing scenario files to the new folder")
	cmd.Flags().BoolVar(&keep, "keep", false, "leave the existing scenario files where they are")
	return cmd
}

// folderChoice decides what happens to existing files (SC-8).
func (s *session) folderChoice(ctx context.Context, service app.Service, projectID, target string) (string, error) {
	folder, err := service.GetScenarioFolder(ctx, app.ProjectRequest{ProjectID: projectID})
	if err != nil {
		return "", err
	}
	if folder.Files == 0 || folder.Dir == target {
		return "", nil
	}
	needed := invalid(fmt.Sprintf("%s holds %s", folder.Dir, count(folder.Files, "scenario file")),
		"pass --move to move them or --keep to leave them")
	if !s.opts.Interactive {
		return "", needed
	}
	answer, err := s.ask(fmt.Sprintf("%s holds %s. Move them or keep them there? [move/keep] ",
		clean(folder.Dir), count(folder.Files, "scenario file")))
	if err != nil {
		return "", err
	}
	if answer != app.FolderMove && answer != app.FolderKeep {
		return "", needed
	}
	return answer, nil
}

func printConfig(w io.Writer, entries []app.ConfigEntry) {
	rows := [][]string{{"KEY", "VALUE", "SOURCE"}}
	for _, entry := range entries {
		rows = append(rows, []string{entry.Key, entry.Value, entry.Source})
	}
	table(w, rows)
}
