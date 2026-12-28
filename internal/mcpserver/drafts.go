package mcpserver

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// scenarioFormat shows an agent what a scenario file looks like.
const scenarioFormat = "\nschema: apiwitness.scenario/v1\nid: create-user\nname: Create a user\nsteps:\n" +
	"  - id: create\n    operation: POST /api/users\n    condition: success\n    request:\n" +
	"      body: {name: Ann, email: \"{{$randomEmail}}\"}\n    assert:\n      - status: 201\n" +
	"        evidence: \"outcome:POST /api/users:success:201\""

type validateInput struct {
	YAML       string `json:"yaml,omitempty" jsonschema:"scenario file text to check"`
	ScenarioID string `json:"scenario_id,omitempty" jsonschema:"or the id of a saved scenario; give one of the two"`
}

type draftInput struct {
	YAML string `json:"yaml" jsonschema:"the whole scenario file text"`
}

func (s *Server) addDraftTools() {
	addTool(s, "validate_scenario",
		"Use before saving a draft: checks a scenario and labels each assertion. Set evidence to the fact id "+
			"that supports an assertion; one without evidence is labelled Needs review. The file looks like this:"+
			scenarioFormat, true,
		func(ctx context.Context, _ *mcp.CallToolRequest, in validateInput) (app.ValidationReport, string, error) {
			report, err := s.service.ValidateScenario(ctx, app.ValidateScenarioRequest{
				ProjectID: s.project, ScenarioID: in.ScenarioID, ScenarioContent: app.ScenarioContent{YAML: in.YAML},
			})
			return report, fmt.Sprintf("Valid: %t, %d issues.", report.Valid, len(report.Issues)), err
		})

	addTool(s, "save_scenario_draft",
		"Use to hand a scenario to the user: saves it as a new draft that a person reviews and approves "+
			"before it can be run or exported. It never replaces a file, so use an id that is not taken. "+
			"The file format is the one of validate_scenario.", false,
		func(ctx context.Context, req *mcp.CallToolRequest, in draftInput) (app.ScenarioView, string, error) {
			view, err := s.service.SaveScenarioDraft(ctx, app.SaveDraftRequest{
				ProjectID: s.project, ScenarioContent: app.ScenarioContent{YAML: in.YAML}, CreatedBy: agentName(req),
			})
			return view, fmt.Sprintf("Draft %s saved, valid %t. Ask the user to approve it "+
				"under Scenarios in the ApiWitness window, or with apiwitness drafts approve %s.", view.ID, view.Report.Valid, view.ID), err
		})
}
