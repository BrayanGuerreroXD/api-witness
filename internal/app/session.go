package app

// The files of an investigation's control folder, which ApiWitness writes for
// the MCP server it has an agent start.
const (
	SessionFile = "investigation.json" // an InvestigationSession
	ModelFile   = "model"              // the model the agent reports, if it does
	ResultsFile = "results.jsonl"      // one TraceResult per submitted trace
)

// InvestigationSession limits an MCP server to one investigation.
type InvestigationSession struct {
	GapID string `json:"gap_id"`
	Agent string `json:"agent"`
}
