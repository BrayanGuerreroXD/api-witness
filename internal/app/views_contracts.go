package app

import "context"

// Contracts compares an OpenAPI file with what the code says. A contract is
// never required and never changes what is known about a project.
type Contracts interface {
	// ImportContract checks a contract and keeps it with the project.
	ImportContract(ctx context.Context, req ContractRequest) (ContractInfo, error)
	// CompareContract compares the given file, or else the imported contract.
	// It stores nothing.
	CompareContract(ctx context.Context, req ContractRequest) (ContractReport, error)
	// RemoveContract forgets the imported contract.
	RemoveContract(ctx context.Context, req ProjectRequest) error
}

// ContractRequest names a project and a contract file, relative to the project
// root or absolute.
type ContractRequest struct {
	ProjectID string `json:"project_id"`
	Path      string `json:"path,omitempty"`
	// BasePath is put before the paths of the contract, and StripBasePath is
	// removed from them, in a comparison. Neither is kept.
	BasePath      string `json:"base_path,omitempty"`
	StripBasePath string `json:"strip_base_path,omitempty"`
}

// ContractNote is something in a contract that was not read.
type ContractNote struct {
	File    string `json:"file"`
	Pointer string `json:"pointer,omitempty"`
	Message string `json:"message"`
}

// ContractInfo describes a contract file.
type ContractInfo struct {
	Path       string         `json:"path"`
	Version    string         `json:"version"`
	Operations int            `json:"operations"`
	Notes      []ContractNote `json:"notes,omitempty"`
}

// ContractEntry is a statement that only one side makes.
type ContractEntry struct {
	Fact FactView `json:"fact"`
	Gaps []Gap    `json:"gaps,omitempty"`
}

// ContractDifference is one subject that the two sides describe differently.
type ContractDifference struct {
	Code     FactView `json:"code"`
	Contract FactView `json:"contract"`
	Fields   []string `json:"fields"`
	Gaps     []Gap    `json:"gaps,omitempty"`
}

// ContractReport is the result of a comparison.
type ContractReport struct {
	ContractInfo
	Imported       bool                 `json:"imported"` // the file is the one kept with the project
	OnlyInCode     []ContractEntry      `json:"only_in_code"`
	OnlyInContract []ContractEntry      `json:"only_in_contract"`
	Different      []ContractDifference `json:"different"`
	Matched        int                  `json:"matched"` // facts that agree
	// Compared counts the operations; the lists hold facts.
	Compared OperationCounts `json:"compared"`
	// BasePath and StripBasePath repeat what was asked.
	BasePath      string `json:"base_path,omitempty"`
	StripBasePath string `json:"strip_base_path,omitempty"`
	// Hint offers a base path under which most operations would match. It is
	// never applied without being asked.
	Hint *BasePathHint `json:"base_path_hint,omitempty"`
	// Gaps name no operation and may explain any statement that only the
	// contract makes.
	Gaps []Gap `json:"gaps,omitempty"`
}

// OperationCounts says how many operations each side has.
type OperationCounts struct {
	Both           int `json:"both"`
	OnlyInCode     int `json:"only_in_code"`
	OnlyInContract int `json:"only_in_contract"`
}

// BasePathHint is one prefix that would let most operations match. Exactly one
// of Add and Strip is set.
type BasePathHint struct {
	Add    string `json:"add,omitempty"`
	Strip  string `json:"strip,omitempty"`
	Shared int    `json:"shared"` // operations of both sides under it
}
