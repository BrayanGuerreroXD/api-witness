package mcpserver

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

type listScenariosInput struct {
	DraftsOnly bool `json:"drafts_only,omitempty" jsonschema:"only drafts waiting for a person"`
	pageInput
}

type scenarioInput struct {
	ScenarioID string `json:"scenario_id" jsonschema:"scenario id as list_scenarios gives it"`
	Draft      bool   `json:"draft,omitempty" jsonschema:"read the draft of this id"`
}

func (s *Server) addScenarioTools() {
	addTool(s, "list_scenarios",
		"Use to see the scenarios and drafts that exist before writing a new one. "+
			"approved false means a person must approve it before a run can be requested.", true,
		func(ctx context.Context, _ *mcp.CallToolRequest, in listScenariosInput) (app.Page[app.ScenarioSummary], string, error) {
			page, err := s.service.ListScenarios(ctx, app.ListScenariosRequest{
				ProjectID: s.project, DraftsOnly: in.DraftsOnly, PageRequest: in.request(),
			})
			return listed(page, err, "scenarios")
		})

	addTool(s, "get_scenario",
		"Use to read one scenario or draft: its file text, validation report and the label of each assertion "+
			"(Needs review means no fact supports it).", true,
		func(ctx context.Context, _ *mcp.CallToolRequest, in scenarioInput) (app.ScenarioView, string, error) {
			view, err := s.service.GetScenario(ctx, app.ScenarioRequest{
				ProjectID: s.project, ScenarioID: in.ScenarioID, Draft: in.Draft,
			})
			return view, fmt.Sprintf("Scenario %s: valid %t, approved %t, draft %t.",
				view.ID, view.Report.Valid, view.Approved, view.Draft), err
		})
}
