package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/brayanguerrero/apiwitness/internal/app"
)

type listGapsInput struct {
	Operation string `json:"operation,omitempty" jsonschema:"only the gaps of this operation"`
	Reason    string `json:"reason,omitempty" jsonschema:"only this reason code, such as dynamic_route"`
	pageInput
}

type searchSymbolsInput struct {
	Query string `json:"query" jsonschema:"part of a class, method or function name"`
	pageInput
}

func (s *Server) addSearchTools() {
	addTool(s, "list_gaps",
		"Use to see what the analysis could not resolve: gap id, reason, symbol, place, candidate "+
			"declarations and the operations it blocks. A trace answers a gap by its id, except one marked "+
			"outside_repository, which code of a library decides. "+
			"Never claim as fact what a gap leaves open.", true,
		func(ctx context.Context, _ *mcp.CallToolRequest, in listGapsInput) (app.Page[app.GapView], string, error) {
			page, err := s.service.ListGaps(ctx, app.ListGapsRequest{
				ProjectID: s.project, Operation: in.Operation,
				Reason: app.GapReason(in.Reason), PageRequest: in.request(),
			})
			return listed(page, err, "gaps")
		})

	addTool(s, "search_symbols",
		"Use to find where something is declared before reading it with get_source.", true,
		func(ctx context.Context, _ *mcp.CallToolRequest, in searchSymbolsInput) (app.Page[app.SymbolView], string, error) {
			page, err := s.service.SearchSymbols(ctx, app.SearchSymbolsRequest{
				ProjectID: s.project, Query: in.Query, PageRequest: in.request(),
			})
			return listed(page, err, "symbols")
		})
}
