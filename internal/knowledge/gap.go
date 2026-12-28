package knowledge

import "slices"

// GapReason says why something could not be resolved.
type GapReason string

// The reason codes.
const (
	GapMultipleImplementations GapReason = "multiple_implementations"
	GapDynamicRoute            GapReason = "dynamic_route"
	GapExternalType            GapReason = "external_type"
	GapGeneratedCode           GapReason = "generated_code"
	GapUnsupportedSyntax       GapReason = "unsupported_syntax"
	GapDynamicDispatch         GapReason = "dynamic_dispatch"
	GapParseError              GapReason = "parse_error"
	GapLimitReached            GapReason = "limit_reached"
)

// GapReasons returns every reason code.
func GapReasons() []GapReason {
	return []GapReason{
		GapMultipleImplementations, GapDynamicRoute, GapExternalType, GapGeneratedCode,
		GapUnsupportedSyntax, GapDynamicDispatch, GapParseError, GapLimitReached,
	}
}

// Valid reports whether r is a known reason.
func (r GapReason) Valid() bool { return slices.Contains(GapReasons(), r) }

// Gap records something that was found but not resolved.
type Gap struct {
	ID         string      `json:"id"`
	Reason     GapReason   `json:"reason"`
	Operation  string      `json:"operation,omitempty"`
	Symbol     string      `json:"symbol,omitempty"`
	Message    string      `json:"message"`
	Source     SourceRef   `json:"source,omitzero"`
	Candidates []SourceRef `json:"candidates,omitempty"`
	Blocks     []string    `json:"blocks,omitempty"`
	// Outside says that code of a library decides what is missing, so no
	// reading or trace of this repository can show it.
	Outside bool `json:"outside_repository,omitempty"`
}

// Framework is a framework detected in one module of a project.
type Framework struct {
	Name     string    `json:"name"`
	Version  string    `json:"version,omitempty"`
	Module   string    `json:"module,omitempty"`
	Evidence SourceRef `json:"evidence,omitzero"`
}

// Extraction is what an analysis found.
type Extraction struct {
	Frameworks []Framework `json:"frameworks,omitempty"`
	Facts      []Fact      `json:"facts,omitempty"`
	Gaps       []Gap       `json:"gaps,omitempty"`
}
