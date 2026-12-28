package cli

import (
	"context"

	"github.com/brayanguerrero/apiwitness/internal/mcpserver"
	"github.com/spf13/cobra"
)

// mcpCommand serves one project to a coding agent on stdin and stdout.
func (s *session) mcpCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Serve one project to coding agents over MCP on stdio",
		Long: "Serve one project to coding agents over the Model Context Protocol on stdio.\n" +
			"An agent starts this command; stdout carries protocol messages only and logs go to stderr.\n" +
			"The server is bound to one project until it ends.",
		Example: "  apiwitness mcp --project users\n  apiwitness mcp --project C:\\work\\users",
		Args:    cobra.NoArgs,
		RunE: s.body(func(ctx context.Context, _ []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			server := mcpserver.New(service, mcpserver.Options{ProjectID: project.ID, Log: s.opts.Err})
			return server.Run(ctx, s.opts.In, s.opts.Out)
		}),
	}
}
