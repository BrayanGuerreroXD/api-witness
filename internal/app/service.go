// Package app is the only door to the product for the CLI, the MCP server and
// the desktop app. It defines the use cases, their requests and their results.
package app

import "context"

// Service is every use case of the product.
type Service interface {
	Projects
	Knowledge
	Scenarios
	Runs
	Approvals
	Exports
	Contracts
	Investigations
	Settings
	Watcher
}

// Projects analyses, finds and removes projects.
type Projects interface {
	// Analyze analyses a folder and registers it as a project. progress may
	// be nil.
	Analyze(ctx context.Context, req AnalyzeRequest, progress ProgressFunc) (ProjectView, error)
	ListProjects(ctx context.Context, req PageRequest) (Page[ProjectSummary], error)
	// ResolveProject returns the project that contains a folder.
	ResolveProject(ctx context.Context, req ResolveProjectRequest) (ProjectSummary, error)
	GetProject(ctx context.Context, req ProjectRequest) (ProjectView, error)
	DeleteProject(ctx context.Context, req DeleteProjectRequest) error
}

// Knowledge reads what is known about a project.
type Knowledge interface {
	ListOperations(ctx context.Context, req ListOperationsRequest) (Page[OperationSummary], error)
	GetOperation(ctx context.Context, req OperationRequest) (OperationView, error)
	ListGaps(ctx context.Context, req ListGapsRequest) (Page[GapView], error)
	SearchSymbols(ctx context.Context, req SearchSymbolsRequest) (Page[SymbolView], error)
	// GetSource returns a bounded, masked excerpt of a project file.
	GetSource(ctx context.Context, req SourceRequest) (SourceView, error)
	OpenInEditor(ctx context.Context, req OpenInEditorRequest) error
	// AcceptHypothesis records that a user accepted a hypothesis. Its origin
	// does not change.
	AcceptHypothesis(ctx context.Context, req FactRequest) (FactView, error)
}

// Scenarios works with scenario files, drafts and their folder.
type Scenarios interface {
	ListScenarios(ctx context.Context, req ListScenariosRequest) (Page[ScenarioSummary], error)
	GetScenario(ctx context.Context, req ScenarioRequest) (ScenarioView, error)
	// NewScenario returns an unsaved starting point for some operations.
	NewScenario(ctx context.Context, req NewScenarioRequest) (ScenarioView, error)
	ValidateScenario(ctx context.Context, req ValidateScenarioRequest) (ValidationReport, error)
	// SaveScenario refuses a file that changed since it was read.
	SaveScenario(ctx context.Context, req SaveScenarioRequest) (ScenarioView, error)
	SaveScenarioDraft(ctx context.Context, req SaveDraftRequest) (ScenarioView, error)
	ApproveDraft(ctx context.Context, req ApproveDraftRequest) (ScenarioView, error)
	RejectDraft(ctx context.Context, req ScenarioRequest) error
	GetScenarioFolder(ctx context.Context, req ProjectRequest) (ScenarioFolder, error)
	SetScenarioFolder(ctx context.Context, req SetScenarioFolderRequest) (ScenarioFolder, error)
}

// Runs plans, executes and reads runs.
type Runs interface {
	// PlanRun returns what a run would send, without sending anything.
	PlanRun(ctx context.Context, req PlanRunRequest) (RunPlan, error)
	// Run executes a scenario on an explicit user action. Cancelling ctx or
	// calling CancelRun stops it. progress may be nil.
	Run(ctx context.Context, req RunRequest, progress ProgressFunc) (RunView, error)
	// CancelRun stops the current request and still runs the always steps; a
	// second call stops those too.
	CancelRun(ctx context.Context, req GetRunRequest) error
	GetRun(ctx context.Context, req GetRunRequest) (RunView, error)
	ListRuns(ctx context.Context, req ListRunsRequest) (Page[RunSummary], error)
	DeleteHistory(ctx context.Context, req ProjectRequest) error
}

// Approvals holds the run requests of agents until a person decides.
type Approvals interface {
	// RequestRun creates a pending request. It sends nothing.
	RequestRun(ctx context.Context, req RunRequestByAgent) (ApprovalView, error)
	ListApprovals(ctx context.Context, req ListApprovalsRequest) (Page[ApprovalView], error)
	// ApproveRun approves a request and performs its single run.
	ApproveRun(ctx context.Context, req DecisionRequest, progress ProgressFunc) (RunView, error)
	RejectRun(ctx context.Context, req DecisionRequest) error
}

// Exports writes scenarios in other formats.
type Exports interface {
	ExportPostman(ctx context.Context, req ExportRequest) (ExportResult, error)
}

// Investigations asks a coding agent to follow gaps and checks its answers.
type Investigations interface {
	ListAgents(ctx context.Context) ([]AgentStatus, error)
	GetConsent(ctx context.Context, req ConsentRequest) (ConsentView, error)
	AcceptConsent(ctx context.Context, req ConsentRequest) (ConsentView, error)
	// Investigate runs an agent on one gap. Cancelling ctx ends the agent.
	// progress may be nil.
	Investigate(ctx context.Context, req InvestigateRequest, progress ProgressFunc) (InvestigationView, error)
	SubmitTrace(ctx context.Context, req SubmitTraceRequest) (TraceResult, error)
	GetTrace(ctx context.Context, req TraceRequest) (TraceView, error)
}

// Settings reads and changes configuration, environments and secrets.
type Settings interface {
	GetSettings(ctx context.Context, req ProjectRequest) (SettingsView, error)
	UpdateSettings(ctx context.Context, req UpdateSettingsRequest) (SettingsView, error)
	ListConfig(ctx context.Context, req ProjectRequest) ([]ConfigEntry, error)
	GetConfig(ctx context.Context, req ConfigRequest) (ConfigEntry, error)
	SetConfig(ctx context.Context, req SetConfigRequest) (ConfigEntry, error)
	ListEnvironments(ctx context.Context, req ProjectRequest) ([]EnvironmentView, error)
	SaveEnvironment(ctx context.Context, req SaveEnvironmentRequest) (EnvironmentView, error)
	RemoveEnvironment(ctx context.Context, req EnvironmentRequest) error
	// SetSecret stores a secret in the credential store. Nothing reads it back.
	SetSecret(ctx context.Context, req SetSecretRequest) error
	// AgentConfig returns, and optionally writes, the configuration that
	// connects an agent to the MCP server.
	AgentConfig(ctx context.Context, req AgentConfigRequest) (AgentConfigView, error)
	Doctor(ctx context.Context, req ProjectRequest) (DoctorReport, error)
}

// Watcher reports changes made by any surface, so that others can refresh.
type Watcher interface {
	Changes(ctx context.Context, req ChangesRequest) (ChangeSet, error)
}
