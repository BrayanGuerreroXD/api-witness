package app

import (
	"fmt"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// Progress is one event of a long operation.
type Progress struct {
	ID      string `json:"id,omitempty"` // run or investigation id, once known
	Stage   string `json:"stage"`
	Message string `json:"message,omitempty"`
	Done    int    `json:"done,omitempty"`
	Total   int    `json:"total,omitempty"` // zero when unknown
}

// ProgressFunc receives progress events. A nil ProgressFunc is allowed.
type ProgressFunc func(Progress)

// PageRequest asks for one page of a list.
type PageRequest struct {
	Cursor string `json:"cursor,omitempty"` // NextCursor of the previous page
	Limit  int    `json:"limit,omitempty"`  // zero means the default
}

// Page is one page of a list. A non-empty NextCursor says the list was cut.
type Page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
	Total      int    `json:"total"`
}

// ProjectRequest names a project.
type ProjectRequest struct {
	ProjectID string `json:"project_id"`
}

// AnalyzeRequest names the folder to analyse.
type AnalyzeRequest struct {
	Path string `json:"path"`
}

// ResolveProjectRequest names a folder inside a registered project.
type ResolveProjectRequest struct {
	Path string `json:"path"`
}

// DeleteProjectRequest removes a project's data. Scenario files are kept
// unless DeleteScenarios is set.
type DeleteProjectRequest struct {
	ProjectID       string `json:"project_id"`
	DeleteScenarios bool   `json:"delete_scenarios,omitempty"`
}

// ProjectSummary identifies a project.
type ProjectSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Root string `json:"root"`
}

// ProjectView is the overview of a project.
type ProjectView struct {
	ProjectSummary
	Frameworks   []Framework       `json:"frameworks,omitempty"`
	Operations   int               `json:"operations"`
	Facts        int               `json:"facts"`
	Gaps         int               `json:"gaps"`
	StaleFacts   int               `json:"stale_facts"`
	GapsByReason map[GapReason]int `json:"gaps_by_reason,omitempty"`
	AnalyzedAt   time.Time         `json:"analyzed_at,omitzero"`
	LastRuns     []RunSummary      `json:"last_runs,omitempty"`
	NextAction   string            `json:"next_action,omitempty"`
	// Notes explain what the analysis took from elsewhere than the code.
	Notes []string `json:"notes,omitempty"`
}

// EvidenceView is one evidence record with an identifier.
type EvidenceView struct {
	ID string `json:"id"`
	Evidence
}

// FactView is a fact as shown to a person or an agent. It is a result only.
type FactView struct {
	ID          string       `json:"id"`
	Kind        FactKind     `json:"kind"`
	Operation   string       `json:"operation,omitempty"`
	Subject     string       `json:"subject,omitempty"`
	Value       Value        `json:"value"`
	Origin      Origin       `json:"origin"`
	Label       Label        `json:"label"`
	ProposedBy  string       `json:"proposed_by,omitempty"`
	Accepted    bool         `json:"accepted,omitempty"`
	Observation *Observation `json:"observation,omitempty"`
	// Observations is the latest one of each environment.
	Observations []Observation  `json:"observations,omitempty"`
	Stale        bool           `json:"stale"`
	Conflicts    []string       `json:"conflicts,omitempty"`
	Evidence     []EvidenceView `json:"evidence,omitempty"`
}

// NewFactView builds the view of a fact, computing its origin and label. The
// evidence ids are the fact id and the position of the record.
func NewFactView(f knowledge.Fact) FactView {
	view := FactView{
		ID: f.ID, Kind: f.Kind, Operation: f.Operation, Subject: f.Subject, Value: f.Value,
		Origin: f.Origin(), Label: f.Label(), ProposedBy: f.ProposedBy,
		Observation: f.Observation, Stale: f.Stale, Conflicts: f.Conflicts,
	}
	for i, e := range f.Evidence {
		view.Evidence = append(view.Evidence, EvidenceView{ID: fmt.Sprintf("%s#%d", f.ID, i+1), Evidence: e})
	}
	return view
}
