package mcpserver

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

type exportInput struct {
	ScenarioID  string `json:"scenario_id" jsonschema:"id of an approved scenario"`
	Environment string `json:"environment,omitempty" jsonschema:"environment to write beside the collection"`
}

func (s *Server) addExportTool() {
	addTool(s, "export_postman",
		"Use to write an approved scenario as a Postman collection into the project's export folder. "+
			"It never replaces a different file. The result lists what Postman cannot express.", false,
		func(ctx context.Context, _ *mcp.CallToolRequest, in exportInput) (app.ExportResult, string, error) {
			result, err := s.service.ExportPostman(ctx, app.ExportRequest{
				ProjectID: s.project, ScenarioID: in.ScenarioID, Environment: in.Environment, RequireApproved: true,
			})
			if err != nil {
				return app.ExportResult{}, "", err
			}
			if result.Files == nil {
				result.Files = []string{}
			}
			return result, fmt.Sprintf("%d files written, %d features not exported.",
				len(result.Files), len(result.Unsupported)), nil
		})
}
