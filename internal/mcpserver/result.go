package mcpserver

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// handler answers one tool call with its structured result and a short text.
type handler[In, Out any] func(ctx context.Context, req *mcp.CallToolRequest, in In) (Out, string, error)

// addTool registers a tool whose failures carry a stable code (CL-10).
func addTool[In, Out any](s *Server, name, description string, readOnly bool, h handler[In, Out]) {
	closed := false
	tool := &mcp.Tool{
		Name: name, Description: description,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly, DestructiveHint: &closed, OpenWorldHint: &closed},
	}
	mcp.AddTool(s.mcp, tool, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		out, summary, err := h(ctx, req, in)
		if err != nil {
			var none Out
			return toolError(err), none, nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: summary}}}, out, nil
	})
}

// toolError turns a failure into a tool result with code, message and hint.
// Errors that are not an app.Error are not described to the agent.
func toolError(err error) *mcp.CallToolResult {
	failure := app.Error{Code: app.CodeInternal, Message: "the tool failed", Hint: "ask the user to start ApiWitness again; apiwitness doctor checks the setup"}
	var known app.Error
	switch {
	case errors.As(err, &known):
		failure = known
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		failure = app.Error{Code: app.CodeCancelled, Message: "the call was cancelled", Hint: "call the tool again"}
	}
	text := failure.Error()
	if failure.Hint != "" {
		text = strings.TrimSuffix(text, ".") + ". Next step: " + failure.Hint
	}
	return &mcp.CallToolResult{
		IsError: true, StructuredContent: failure,
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}
}

// observe logs every tool call and gives arguments rejected by an input schema
// the same error shape as every other failure.
func (s *Server) observe(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		call, ok := req.(*mcp.CallToolRequest)
		if !ok {
			return next(ctx, method, req)
		}
		start := time.Now()
		result, err := next(ctx, method, req)
		code := ""
		if res, ok := result.(*mcp.CallToolResult); ok && res != nil && res.IsError {
			if res.StructuredContent == nil {
				*res = *toolError(app.Error{
					Code: app.CodeInvalidInput, Message: textOf(res),
					Hint: "send only the arguments of the input schema of " + call.Params.Name,
				})
			}
			if failure, ok := res.StructuredContent.(app.Error); ok {
				code = failure.Code
			}
		} else if err != nil {
			code = "protocol_error"
		}
		s.log.Info("tool call", "tool", call.Params.Name, "duration", time.Since(start), "code", code)
		return result, err
	}
}

func textOf(res *mcp.CallToolResult) string {
	for _, content := range res.Content {
		if text, ok := content.(*mcp.TextContent); ok {
			return text.Text
		}
	}
	return "the arguments are not valid"
}
