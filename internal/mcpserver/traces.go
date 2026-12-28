package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brayanguerrero/apiwitness/internal/app"
)

type traceInput struct {
	Trace map[string]any `json:"trace" jsonschema:"the trace: ordered source citations that answer one gap"`
	Model string         `json:"model,omitempty" jsonschema:"the model that produced the trace"`
}

func (s *Server) addTraceTool() {
	addTool(s, "submit_trace",
		"Use to answer a gap with cited source lines, which are checked before anything is stored. "+
			"Not available in this version: it returns not_implemented.", false,
		func(ctx context.Context, req *mcp.CallToolRequest, in traceInput) (app.TraceResult, string, error) {
			trace, err := json.Marshal(in.Trace)
			if err != nil {
				return app.TraceResult{}, "", fmt.Errorf("encode the trace: %w", err)
			}
			result, err := s.service.SubmitTrace(ctx, app.SubmitTraceRequest{
				ProjectID: s.project, Trace: trace, Agent: agentName(req), Model: in.Model,
			})
			return result, fmt.Sprintf("Trace accepted: %t.", result.Accepted), err
		})
}

// agentName is the name the client gave when it connected.
func agentName(req *mcp.CallToolRequest) string {
	if req.Session != nil {
		if params := req.Session.InitializeParams(); params != nil && params.ClientInfo != nil {
			return params.ClientInfo.Name
		}
	}
	return "unknown agent"
}
