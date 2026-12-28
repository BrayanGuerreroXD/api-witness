package knowledge

// EvidenceType says what kind of support a record gives.
type EvidenceType string

// The evidence types.
const (
	EvidenceSource   EvidenceType = "source"
	EvidenceRule     EvidenceType = "rule"
	EvidenceContract EvidenceType = "contract"
	EvidenceTrace    EvidenceType = "trace"
)

// SourceRef points at lines of a project file. Path is relative to the project
// root and uses slashes; lines start at 1 and are inclusive. Hash is the
// HashSnippet of those lines.
type SourceRef struct {
	Path      string `json:"path,omitempty"`
	StartLine int    `json:"start_line,omitempty"`
	EndLine   int    `json:"end_line,omitempty"`
	Symbol    string `json:"symbol,omitempty"`
	Hash      string `json:"hash,omitempty"`
}

// RuleRef names a framework rule and the source that triggers it. The trigger
// belongs here: adding it again as a source record would make the fact
// declared.
type RuleRef struct {
	ID              string    `json:"id"`
	Framework       string    `json:"framework"`
	VersionRange    string    `json:"version_range,omitempty"`    // empty: holds for every version
	DetectedVersion string    `json:"detected_version,omitempty"` // empty: not detected
	DocURL          string    `json:"doc_url,omitempty"`
	Trigger         SourceRef `json:"trigger,omitzero"`
}

// ContractRef points into an API description file.
type ContractRef struct {
	Path    string `json:"path"`
	Pointer string `json:"pointer"` // JSON pointer
	Hash    string `json:"hash"`
}

// TraceRef records an agent's checked explanation.
type TraceRef struct {
	ID          string      `json:"id"`
	Agent       string      `json:"agent"`
	Model       string      `json:"model"`
	Citations   []SourceRef `json:"citations"`
	Assumptions []string    `json:"assumptions,omitempty"`
}

// Evidence is one record supporting a fact. Exactly the field that matches
// Type is set.
type Evidence struct {
	Type   EvidenceType `json:"type"`
	Source *SourceRef   `json:"source,omitempty"`
	// Parts lists the other places of one statement written in several
	// places, such as a class prefix and a method path. Source records only.
	Parts    []SourceRef  `json:"parts,omitempty"`
	Rule     *RuleRef     `json:"rule,omitempty"`
	Contract *ContractRef `json:"contract,omitempty"`
	Trace    *TraceRef    `json:"trace,omitempty"`
}
