package mcpserver

import (
	"strings"
	"unicode"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// maxAgentName bounds the name a client gives for itself.
const maxAgentName = 60

// agentName is the name the client gave when it connected, made safe to store
// and show.
func agentName(req *mcp.CallToolRequest) string {
	name := ""
	if req.Session != nil {
		if params := req.Session.InitializeParams(); params != nil && params.ClientInfo != nil {
			name = params.ClientInfo.Name
		}
	}
	name = strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, name)
	if runes := []rune(name); len(runes) > maxAgentName {
		name = string(runes[:maxAgentName])
	}
	if name = strings.TrimSpace(name); name == "" {
		return "unknown agent"
	}
	return name
}
