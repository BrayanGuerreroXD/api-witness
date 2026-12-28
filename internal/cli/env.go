package cli

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

// environmentList is the data of env list.
type environmentList struct {
	Environments []app.EnvironmentView `json:"environments"`
}

func (s *session) envCommand() *cobra.Command {
	return group("env", "Manage environments and secret references",
		"  apiwitness env add local --url http://localhost:8080\n  apiwitness env list",
		s.envAddCommand(), s.envListCommand(), s.envRemoveCommand())
}

func (s *session) envListCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List environments",
		Example: "  apiwitness env list --json",
		Args:    cobra.NoArgs,
		RunE: s.body(func(ctx context.Context, _ []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			environments, err := service.ListEnvironments(ctx, app.ProjectRequest{ProjectID: project.ID})
			if err != nil {
				return err
			}
			data := environmentList{Environments: append([]app.EnvironmentView{}, environments...)}
			return s.result(data, func(w io.Writer) { printEnvironments(w, data.Environments) })
		}),
	}
}

func (s *session) envRemoveCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "remove <name>",
		Short:   "Remove an environment",
		Example: "  apiwitness env remove staging",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			err = service.RemoveEnvironment(ctx, app.EnvironmentRequest{ProjectID: project.ID, Name: args[0]})
			if err != nil {
				return err
			}
			data := struct {
				Removed string `json:"removed"`
			}{args[0]}
			return s.result(data, func(w io.Writer) { fmt.Fprintf(w, "Removed %s\n", clean(args[0])) })
		}),
	}
}

func printEnvironments(w io.Writer, environments []app.EnvironmentView) {
	rows := [][]string{{"NAME", "ADDRESS", "AUTH", "SECRETS", "ALLOWS", "VARS"}}
	for _, e := range environments {
		var references, allows []string
		for _, reference := range []string{e.Auth.Token, e.Auth.Password, e.Auth.Value} {
			if reference != "" {
				references = append(references, reference)
			}
		}
		for _, allowed := range []struct {
			on   bool
			name string
		}{{e.AllowNonLoopback, "non-loopback"}, {e.AllowUnattended, "unattended"}, {e.FollowRedirects, "redirects"}} {
			if allowed.on {
				allows = append(allows, allowed.name)
			}
		}
		var vars []string
		for _, name := range slices.Sorted(maps.Keys(e.Vars)) {
			vars = append(vars, name+"="+e.Vars[name])
		}
		rows = append(rows, []string{e.Name, e.BaseURL, e.Auth.Type,
			strings.Join(references, " "), strings.Join(allows, " "), strings.Join(vars, " ")})
	}
	table(w, rows)
}
