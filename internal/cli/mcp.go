package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/mcpserver"
	"github.com/spf13/cobra"
)

// mcpCommand serves one project to a coding agent on stdin and stdout.
func (s *session) mcpCommand() *cobra.Command {
	var investigation string
	cmd := &cobra.Command{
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
			options := mcpserver.Options{ProjectID: project.ID, Log: s.opts.Err}
			if investigation != "" {
				if options.Investigation, err = readInvestigation(s.abs(investigation)); err != nil {
					return err
				}
			}
			return mcpserver.New(service, options).Run(ctx, s.opts.In, s.opts.Out)
		}),
	}
	// ApiWitness passes this to the server it has an agent start.
	cmd.Flags().StringVar(&investigation, "investigation", "", "control folder of an investigation")
	_ = cmd.Flags().MarkHidden("investigation") // the flag exists
	cmd.AddCommand(s.mcpInstallCommand())
	return cmd
}

// readInvestigation reads what limits the server to one investigation. A
// server that cannot read it serves nothing, never everything.
func readInvestigation(dir string) (*mcpserver.Investigation, error) {
	out := &mcpserver.Investigation{Dir: dir}
	data, err := os.ReadFile(filepath.Join(dir, app.SessionFile))
	if err == nil {
		err = json.Unmarshal(data, &out.InvestigationSession)
	}
	if err != nil || out.GapID == "" || out.Agent == "" {
		return nil, invalid("the investigation folder cannot be read", "start investigations with apiwitness investigate")
	}
	return out, nil
}
