package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brayanguerrero/apiwitness/internal/app"
)

// Investigation limits a server to one investigation that ApiWitness started.
type Investigation struct {
	app.InvestigationSession
	// Dir is the control folder: it may hold the model of the agent, and every
	// verdict on a trace is appended there.
	Dir string
}

const submitTraceHelp = "Use to answer a gap: an ordered chain of cited source lines, from the symbol of " +
	"the gap to the conclusion. Each step starts where the one before ended; a call never jumps from an " +
	"interface to an implementation without its own \"implements\" step; quote code exactly. The trace is " +
	"checked before anything is stored. If it is rejected, correct what the failures say; only two " +
	"corrections are allowed. An accepted trace is labelled Traced by agent. Set model to your model name."

// traceResultSchema describes app.TraceResult.
const traceResultSchema = `{"type":"object","required":["accepted","attempts_left"],"properties":{
	"accepted":{"type":"boolean"},"trace_id":{"type":"string"},"attempts_left":{"type":"integer"},
	"fact_ids":{"type":"array","items":{"type":"string"}},
	"failures":{"type":"array","items":{"type":"object","required":["check","message"],"properties":{
		"check":{"type":"string"},"step":{"type":"integer"},"message":{"type":"string"}}}}}}`

// traceInputSchema wraps the schema of a trace into the input of submit_trace.
// The definitions move to the root, where the references look for them.
func traceInputSchema() (map[string]any, error) {
	data, err := app.TraceSchema()
	if err != nil {
		return nil, fmt.Errorf("read the trace schema: %w", err)
	}
	var trace map[string]any
	if err := json.Unmarshal(data, &trace); err != nil {
		return nil, fmt.Errorf("parse the trace schema: %w", err)
	}
	definitions := trace["$defs"]
	delete(trace, "$defs")
	delete(trace, "$schema")
	delete(trace, "$id")
	return map[string]any{
		"type": "object", "additionalProperties": false, "required": []string{"trace"}, "$defs": definitions,
		"properties": map[string]any{
			"trace": trace,
			"model": map[string]any{"type": "string", "description": "the model that produced the trace"},
		},
	}, nil
}

// addTraceTool registers submit_trace. The arguments are checked by the
// service, not by the SDK, so that a malformed trace is answered like any
// other rejected one.
func (s *Server) addTraceTool() {
	input, err := traceInputSchema()
	if err != nil { // the schema is embedded and covered by tests
		input = map[string]any{"type": "object"}
	}
	closed := false
	s.mcp.AddTool(&mcp.Tool{
		Name: "submit_trace", Description: submitTraceHelp,
		InputSchema: input, OutputSchema: json.RawMessage(traceResultSchema),
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &closed, OpenWorldHint: &closed},
	}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := s.submit(ctx, req)
		if err != nil {
			return toolError(err), nil
		}
		return &mcp.CallToolResult{
			StructuredContent: result,
			Content:           []mcp.Content{&mcp.TextContent{Text: verdict(result)}},
		}, nil
	})
}

func (s *Server) submit(ctx context.Context, req *mcp.CallToolRequest) (app.TraceResult, error) {
	var in struct {
		Trace json.RawMessage `json:"trace"`
		Model string          `json:"model"`
	}
	decoder := json.NewDecoder(bytes.NewReader(req.Params.Arguments))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&in); err != nil || len(in.Trace) == 0 {
		return app.TraceResult{}, app.Error{
			Code: app.CodeInvalidInput, Message: "the arguments are not a trace",
			Hint: "send trace, and optionally model, as the input schema of submit_trace says",
		}
	}
	request := app.SubmitTraceRequest{ProjectID: s.project, Trace: in.Trace, Agent: agentName(req), Model: in.Model}
	if s.investigation != nil {
		if err := s.investigation.limit(&request); err != nil {
			return app.TraceResult{}, err
		}
	}
	result, err := s.service.SubmitTrace(ctx, request)
	if err == nil && s.investigation != nil {
		err = s.investigation.record(result)
	}
	return result, err
}

// limit refuses another gap than the one the user selected (IN-18), and names
// the agent ApiWitness started and the model it reported.
func (i *Investigation) limit(request *app.SubmitTraceRequest) error {
	var named struct {
		GapID string `json:"gap_id"`
	}
	if err := json.Unmarshal(request.Trace, &named); err != nil || named.GapID != i.GapID {
		return app.Error{
			Code: app.CodeBlockedByPolicy, Message: "this investigation is about one gap only",
			Hint: "submit a trace whose gap_id is " + i.GapID,
		}
	}
	request.Agent = i.Agent
	if model, err := os.ReadFile(filepath.Join(i.Dir, app.ModelFile)); err == nil && len(model) > 0 {
		request.Model = strings.TrimSpace(string(model))
	}
	return nil
}

func (i *Investigation) record(result app.TraceResult) (err error) {
	line, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("encode the verdict: %w", err)
	}
	file, err := os.OpenFile(filepath.Join(i.Dir, app.ResultsFile), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("record the verdict: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}()
	_, err = file.Write(append(line, '\n'))
	return err
}

// verdict is the text of a result: what the agent needs to correct a trace.
func verdict(result app.TraceResult) string {
	if result.Accepted {
		return "Trace accepted: " + result.TraceID + "."
	}
	text := "Trace rejected."
	for _, f := range result.Failures {
		text += fmt.Sprintf(" %s step %d: %s.", f.Check, f.Step, strings.TrimSuffix(f.Message, "."))
	}
	return text + fmt.Sprintf(" Corrections left: %d.", result.AttemptsLeft)
}
