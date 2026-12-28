package mcpserver

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// labelHelp explains the labels wherever facts are returned (CL-8).
const labelHelp = " Every fact has an id, an origin and label (Declared: stated by one place in the code; " +
	"Derived: several places connected by the reader; Framework rule: behaviour of the detected version; " +
	"Traced by agent: a checked trace; Needs review: unproven), the latest observation of runs in each environment, " +
	"freshness (stale means the cited code changed) and evidence ids."

type noInput struct{}

type listOperationsInput struct {
	Filter string `json:"filter,omitempty" jsonschema:"text matched against method and path"`
	pageInput
}

type operationInput struct {
	Operation string `json:"operation" jsonschema:"operation id as list_operations gives it, such as POST /api/users"`
}

func (s *Server) addProjectTools() {
	addTool(s, "get_project",
		"Call this first. Returns the project this server is bound to: frameworks, counts of operations, "+
			"facts, gaps and stale facts, last runs and the suggested next action.", true,
		func(ctx context.Context, _ *mcp.CallToolRequest, _ noInput) (app.ProjectView, string, error) {
			view, err := s.service.GetProject(ctx, app.ProjectRequest{ProjectID: s.project})
			return view, fmt.Sprintf("Project %s: %d operations, %d facts, %d gaps, %d stale facts.",
				view.ID, view.Operations, view.Facts, view.Gaps, view.StaleFacts), err
		})

	addTool(s, "list_operations",
		"Use to find the endpoints of the API and their operation ids, with counts of facts, gaps and stale facts.", true,
		func(ctx context.Context, _ *mcp.CallToolRequest, in listOperationsInput) (app.Page[app.OperationSummary], string, error) {
			page, err := s.service.ListOperations(ctx, app.ListOperationsRequest{
				ProjectID: s.project, Filter: in.Filter, PageRequest: in.request(),
			})
			return listed(page, err, "operations")
		})

	addTool(s, "get_operation",
		"Use before writing a scenario step: everything known about one operation. gap_details lists "+
			"its gaps with id, symbol, candidates and blocks."+labelHelp, true,
		func(ctx context.Context, _ *mcp.CallToolRequest, in operationInput) (app.OperationView, string, error) {
			view, err := s.service.GetOperation(ctx, app.OperationRequest{ProjectID: s.project, Operation: in.Operation})
			return view, fmt.Sprintf("%s: %d facts, %d gaps, %d stale facts.",
				view.ID, view.Facts, len(view.GapDetails), view.StaleFacts), err
		})
}
