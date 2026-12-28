package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

// mcpInstallCommand connects an agent to the server of a project.
func (s *session) mcpInstallCommand() *cobra.Command {
	var write bool
	cmd := &cobra.Command{
		Use:   "install <claude|opencode|codex>",
		Short: "Print, or write, the configuration that connects an agent",
		Long: "Print the configuration that connects an agent to the MCP server of the project.\n" +
			"With --write, add it to the project file of the agent (.mcp.json or opencode.json) in\n" +
			"the project folder, keeping what is there. User-level configuration is never touched.",
		Example: "  apiwitness mcp install claude\n  apiwitness mcp install opencode --write",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			request := app.AgentConfigRequest{ProjectID: project.ID, Agent: strings.ToLower(args[0])}
			view, err := service.AgentConfig(ctx, request)
			if err != nil {
				return err
			}
			if write {
				if !s.opts.Interactive {
					return app.Error{
						Code: app.CodeBlockedByPolicy, Message: "writing the file needs a confirmation on a terminal",
						Hint: "run this command yourself, or copy the printed configuration",
					}
				}
				fmt.Fprintf(s.opts.Err, "%s\nFile: %s\n", cleanBlock(view.Content), clean(view.Path))
				answer, err := s.ask("Write this configuration to the file? [y/N] ")
				if err != nil {
					return err
				}
				if answer != "y" && answer != "yes" {
					return app.Error{Code: app.CodeCancelled, Message: "the file was not written"}
				}
				request.Write = true
				if view, err = service.AgentConfig(ctx, request); err != nil {
					return err
				}
			}
			return s.result(view, func(w io.Writer) {
				if view.Written {
					fmt.Fprintf(w, "Wrote %s\n", clean(view.Path))
					return
				}
				fmt.Fprintln(w, cleanBlock(view.Content))
				if view.Path != "" {
					fmt.Fprintf(s.opts.Err, "Put it in %s, or run again with --write.\n", clean(view.Path))
				}
			})
		}),
	}
	cmd.Flags().BoolVar(&write, "write", false, "write the project file of the agent, after asking")
	return cmd
}
