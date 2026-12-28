package app

import "time"

// FileTarget is a scenario file and where to run it, for someone who has no
// project: nothing is registered and no history is kept.
type FileTarget struct {
	File    string            `json:"file"`
	BaseURL string            `json:"base_url"`
	Vars    map[string]string `json:"vars,omitempty"`
	Token   string            `json:"token,omitempty"` // env:NAME of a bearer token
}

// PlanRunRequest names what would run and where.
type PlanRunRequest struct {
	ProjectID   string `json:"project_id"`
	ScenarioID  string `json:"scenario_id"`
	Environment string `json:"environment"`
	// Standalone, when set, replaces the three fields above.
	Standalone *FileTarget `json:"standalone,omitempty"`
}

// RunPlan is what a person sees before a run: the target, the requests and the
// assertions nothing proves.
type RunPlan struct {
	ScenarioID      string            `json:"scenario_id"`
	ScenarioName    string            `json:"scenario_name"`
	ScenarioHash    string            `json:"scenario_hash"`
	Environment     string            `json:"environment"`
	BaseURL         string            `json:"base_url"`
	AllowUnattended bool              `json:"allow_unattended"`
	Requests        []RecordedRequest `json:"requests"` // masked; variables unresolved
	Unproven        []AssertionLabel  `json:"unproven,omitempty"`
	Note            string            `json:"note,omitempty"` // why labels are weaker than usual
}

// RunRequest starts a run on an explicit user action.
type RunRequest struct {
	ProjectID   string `json:"project_id"`
	ScenarioID  string `json:"scenario_id"`
	Environment string `json:"environment"`
	// ScenarioHash, when set, refuses a file that changed since PlanRun.
	ScenarioHash string `json:"scenario_hash,omitempty"`
	// Unattended says nobody confirmed this run. It needs an environment
	// that allows it.
	Unattended bool `json:"unattended,omitempty"`
	// Standalone, when set, replaces the project, scenario and environment.
	Standalone *FileTarget `json:"standalone,omitempty"`
}

// GetRunRequest names a run, or the approval request that will produce it.
type GetRunRequest struct {
	ProjectID string `json:"project_id"`
	RunID     string `json:"run_id"`
}

// The statuses of a RunView.
const (
	StatusPending  = "pending"
	StatusRunning  = "running"
	StatusFinished = "finished"
	StatusRejected = "rejected"
	StatusExpired  = "expired"
)

// RunView is a run or the request waiting for it.
type RunView struct {
	Status     string `json:"status"`
	ApprovalID string `json:"approval_id,omitempty"`
	Run        *Run   `json:"run,omitempty"` // set once it started
	Note       string `json:"note,omitempty"`
}

// ListRunsRequest lists history, newest first.
type ListRunsRequest struct {
	ProjectID  string `json:"project_id"`
	ScenarioID string `json:"scenario_id,omitempty"`
	PageRequest
}

// RunSummary is one row of the history.
type RunSummary struct {
	ID          string            `json:"id"`
	ScenarioID  string            `json:"scenario_id"`
	Environment string            `json:"environment"`
	State       RunState          `json:"state"`
	StartedAt   time.Time         `json:"started_at"`
	FinishedAt  time.Time         `json:"finished_at,omitzero"`
	Steps       map[StepState]int `json:"steps,omitempty"` // count per state
}

// RunRequestByAgent asks a person to allow one run.
type RunRequestByAgent struct {
	ProjectID   string `json:"project_id"`
	ScenarioID  string `json:"scenario_id"`
	Environment string `json:"environment"`
	RequestedBy string `json:"requested_by"`
}

// ApprovalView is one run request.
type ApprovalView struct {
	ID          string    `json:"id"`
	State       string    `json:"state"` // a Status constant
	Code        string    `json:"code"`  // typed by the person who approves
	RequestedBy string    `json:"requested_by"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	Plan        RunPlan   `json:"plan"`
}

// ListApprovalsRequest lists run requests.
type ListApprovalsRequest struct {
	ProjectID string `json:"project_id"`
	State     string `json:"state,omitempty"` // empty lists all
	PageRequest
}

// DecisionRequest approves or rejects a run request.
type DecisionRequest struct {
	ProjectID  string `json:"project_id"`
	ApprovalID string `json:"approval_id"`
	Code       string `json:"code,omitempty"`
}

// ExportRequest exports one scenario.
type ExportRequest struct {
	ProjectID   string `json:"project_id"`
	ScenarioID  string `json:"scenario_id"`
	Environment string `json:"environment,omitempty"`
	Out         string `json:"out,omitempty"` // empty uses the export folder
	Overwrite   bool   `json:"overwrite,omitempty"`
	// RequireApproved refuses drafts and unapproved agent scenarios.
	RequireApproved bool `json:"require_approved,omitempty"`
}

// ExportNote is something the target format cannot represent.
type ExportNote struct {
	StepID  string `json:"step_id,omitempty"`
	Feature string `json:"feature"`
	Message string `json:"message"`
}

// ExportResult lists what was written and what was left out.
type ExportResult struct {
	Files       []string     `json:"files"`
	Unsupported []ExportNote `json:"unsupported,omitempty"`
}
