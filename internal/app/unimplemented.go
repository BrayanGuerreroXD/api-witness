package app

import "context"

// Unimplemented implements Service by returning an Error with
// CodeNotImplemented. Embed it to add use cases one at a time.
type Unimplemented struct{}

var _ Service = Unimplemented{}

func notImplemented(useCase string) error {
	return Error{
		Code:    CodeNotImplemented,
		Message: useCase + " is not available in this version",
		Hint:    "use a version of ApiWitness that includes it",
	}
}

// Analyze returns a not_implemented error.
func (Unimplemented) Analyze(_ context.Context, _ AnalyzeRequest, _ ProgressFunc) (ProjectView, error) {
	return ProjectView{}, notImplemented("Analyze")
}

// ListProjects returns a not_implemented error.
func (Unimplemented) ListProjects(_ context.Context, _ PageRequest) (Page[ProjectSummary], error) {
	return Page[ProjectSummary]{}, notImplemented("ListProjects")
}

// ResolveProject returns a not_implemented error.
func (Unimplemented) ResolveProject(_ context.Context, _ ResolveProjectRequest) (ProjectSummary, error) {
	return ProjectSummary{}, notImplemented("ResolveProject")
}

// GetProject returns a not_implemented error.
func (Unimplemented) GetProject(_ context.Context, _ ProjectRequest) (ProjectView, error) {
	return ProjectView{}, notImplemented("GetProject")
}

// DeleteProject returns a not_implemented error.
func (Unimplemented) DeleteProject(_ context.Context, _ DeleteProjectRequest) error {
	return notImplemented("DeleteProject")
}

// ListOperations returns a not_implemented error.
func (Unimplemented) ListOperations(_ context.Context, _ ListOperationsRequest) (Page[OperationSummary], error) {
	return Page[OperationSummary]{}, notImplemented("ListOperations")
}

// GetOperation returns a not_implemented error.
func (Unimplemented) GetOperation(_ context.Context, _ OperationRequest) (OperationView, error) {
	return OperationView{}, notImplemented("GetOperation")
}

// ListGaps returns a not_implemented error.
func (Unimplemented) ListGaps(_ context.Context, _ ListGapsRequest) (Page[GapView], error) {
	return Page[GapView]{}, notImplemented("ListGaps")
}

// SearchSymbols returns a not_implemented error.
func (Unimplemented) SearchSymbols(_ context.Context, _ SearchSymbolsRequest) (Page[SymbolView], error) {
	return Page[SymbolView]{}, notImplemented("SearchSymbols")
}

// GetSource returns a not_implemented error.
func (Unimplemented) GetSource(_ context.Context, _ SourceRequest) (SourceView, error) {
	return SourceView{}, notImplemented("GetSource")
}

// OpenInEditor returns a not_implemented error.
func (Unimplemented) OpenInEditor(_ context.Context, _ OpenInEditorRequest) error {
	return notImplemented("OpenInEditor")
}

// AcceptHypothesis returns a not_implemented error.
func (Unimplemented) AcceptHypothesis(_ context.Context, _ FactRequest) (FactView, error) {
	return FactView{}, notImplemented("AcceptHypothesis")
}

// ListScenarios returns a not_implemented error.
func (Unimplemented) ListScenarios(_ context.Context, _ ListScenariosRequest) (Page[ScenarioSummary], error) {
	return Page[ScenarioSummary]{}, notImplemented("ListScenarios")
}

// GetScenario returns a not_implemented error.
func (Unimplemented) GetScenario(_ context.Context, _ ScenarioRequest) (ScenarioView, error) {
	return ScenarioView{}, notImplemented("GetScenario")
}

// NewScenario returns a not_implemented error.
func (Unimplemented) NewScenario(_ context.Context, _ NewScenarioRequest) (ScenarioView, error) {
	return ScenarioView{}, notImplemented("NewScenario")
}

// ValidateScenario returns a not_implemented error.
func (Unimplemented) ValidateScenario(_ context.Context, _ ValidateScenarioRequest) (ValidationReport, error) {
	return ValidationReport{}, notImplemented("ValidateScenario")
}

// SaveScenario returns a not_implemented error.
func (Unimplemented) SaveScenario(_ context.Context, _ SaveScenarioRequest) (ScenarioView, error) {
	return ScenarioView{}, notImplemented("SaveScenario")
}

// SaveScenarioDraft returns a not_implemented error.
func (Unimplemented) SaveScenarioDraft(_ context.Context, _ SaveDraftRequest) (ScenarioView, error) {
	return ScenarioView{}, notImplemented("SaveScenarioDraft")
}

// ApproveDraft returns a not_implemented error.
func (Unimplemented) ApproveDraft(_ context.Context, _ ApproveDraftRequest) (ScenarioView, error) {
	return ScenarioView{}, notImplemented("ApproveDraft")
}

// RejectDraft returns a not_implemented error.
func (Unimplemented) RejectDraft(_ context.Context, _ ScenarioRequest) error {
	return notImplemented("RejectDraft")
}

// GetScenarioFolder returns a not_implemented error.
func (Unimplemented) GetScenarioFolder(_ context.Context, _ ProjectRequest) (ScenarioFolder, error) {
	return ScenarioFolder{}, notImplemented("GetScenarioFolder")
}

// SetScenarioFolder returns a not_implemented error.
func (Unimplemented) SetScenarioFolder(_ context.Context, _ SetScenarioFolderRequest) (ScenarioFolder, error) {
	return ScenarioFolder{}, notImplemented("SetScenarioFolder")
}

// PlanRun returns a not_implemented error.
func (Unimplemented) PlanRun(_ context.Context, _ PlanRunRequest) (RunPlan, error) {
	return RunPlan{}, notImplemented("PlanRun")
}

// Run returns a not_implemented error.
func (Unimplemented) Run(_ context.Context, _ RunRequest, _ ProgressFunc) (RunView, error) {
	return RunView{}, notImplemented("Run")
}

// CancelRun returns a not_implemented error.
func (Unimplemented) CancelRun(_ context.Context, _ GetRunRequest) error {
	return notImplemented("CancelRun")
}

// GetRun returns a not_implemented error.
func (Unimplemented) GetRun(_ context.Context, _ GetRunRequest) (RunView, error) {
	return RunView{}, notImplemented("GetRun")
}

// ListRuns returns a not_implemented error.
func (Unimplemented) ListRuns(_ context.Context, _ ListRunsRequest) (Page[RunSummary], error) {
	return Page[RunSummary]{}, notImplemented("ListRuns")
}

// DeleteHistory returns a not_implemented error.
func (Unimplemented) DeleteHistory(_ context.Context, _ ProjectRequest) error {
	return notImplemented("DeleteHistory")
}

// RequestRun returns a not_implemented error.
func (Unimplemented) RequestRun(_ context.Context, _ RunRequestByAgent) (ApprovalView, error) {
	return ApprovalView{}, notImplemented("RequestRun")
}

// ListApprovals returns a not_implemented error.
func (Unimplemented) ListApprovals(_ context.Context, _ ListApprovalsRequest) (Page[ApprovalView], error) {
	return Page[ApprovalView]{}, notImplemented("ListApprovals")
}

// ApproveRun returns a not_implemented error.
func (Unimplemented) ApproveRun(_ context.Context, _ DecisionRequest, _ ProgressFunc) (RunView, error) {
	return RunView{}, notImplemented("ApproveRun")
}

// RejectRun returns a not_implemented error.
func (Unimplemented) RejectRun(_ context.Context, _ DecisionRequest) error {
	return notImplemented("RejectRun")
}

// ExportPostman returns a not_implemented error.
func (Unimplemented) ExportPostman(_ context.Context, _ ExportRequest) (ExportResult, error) {
	return ExportResult{}, notImplemented("ExportPostman")
}

// ListAgents returns a not_implemented error.
func (Unimplemented) ListAgents(_ context.Context) ([]AgentStatus, error) {
	return nil, notImplemented("ListAgents")
}

// GetConsent returns a not_implemented error.
func (Unimplemented) GetConsent(_ context.Context, _ ConsentRequest) (ConsentView, error) {
	return ConsentView{}, notImplemented("GetConsent")
}

// AcceptConsent returns a not_implemented error.
func (Unimplemented) AcceptConsent(_ context.Context, _ ConsentRequest) (ConsentView, error) {
	return ConsentView{}, notImplemented("AcceptConsent")
}

// Investigate returns a not_implemented error.
func (Unimplemented) Investigate(_ context.Context, _ InvestigateRequest, _ ProgressFunc) (InvestigationView, error) {
	return InvestigationView{}, notImplemented("Investigate")
}

// SubmitTrace returns a not_implemented error.
func (Unimplemented) SubmitTrace(_ context.Context, _ SubmitTraceRequest) (TraceResult, error) {
	return TraceResult{}, notImplemented("SubmitTrace")
}

// GetTrace returns a not_implemented error.
func (Unimplemented) GetTrace(_ context.Context, _ TraceRequest) (TraceView, error) {
	return TraceView{}, notImplemented("GetTrace")
}

// GetSettings returns a not_implemented error.
func (Unimplemented) GetSettings(_ context.Context, _ ProjectRequest) (SettingsView, error) {
	return SettingsView{}, notImplemented("GetSettings")
}

// UpdateSettings returns a not_implemented error.
func (Unimplemented) UpdateSettings(_ context.Context, _ UpdateSettingsRequest) (SettingsView, error) {
	return SettingsView{}, notImplemented("UpdateSettings")
}

// ListConfig returns a not_implemented error.
func (Unimplemented) ListConfig(_ context.Context, _ ProjectRequest) ([]ConfigEntry, error) {
	return nil, notImplemented("ListConfig")
}

// GetConfig returns a not_implemented error.
func (Unimplemented) GetConfig(_ context.Context, _ ConfigRequest) (ConfigEntry, error) {
	return ConfigEntry{}, notImplemented("GetConfig")
}

// SetConfig returns a not_implemented error.
func (Unimplemented) SetConfig(_ context.Context, _ SetConfigRequest) (ConfigEntry, error) {
	return ConfigEntry{}, notImplemented("SetConfig")
}

// ListEnvironments returns a not_implemented error.
func (Unimplemented) ListEnvironments(_ context.Context, _ ProjectRequest) ([]EnvironmentView, error) {
	return nil, notImplemented("ListEnvironments")
}

// SaveEnvironment returns a not_implemented error.
func (Unimplemented) SaveEnvironment(_ context.Context, _ SaveEnvironmentRequest) (EnvironmentView, error) {
	return EnvironmentView{}, notImplemented("SaveEnvironment")
}

// RemoveEnvironment returns a not_implemented error.
func (Unimplemented) RemoveEnvironment(_ context.Context, _ EnvironmentRequest) error {
	return notImplemented("RemoveEnvironment")
}

// SetSecret returns a not_implemented error.
func (Unimplemented) SetSecret(_ context.Context, _ SetSecretRequest) error {
	return notImplemented("SetSecret")
}

// AgentConfig returns a not_implemented error.
func (Unimplemented) AgentConfig(_ context.Context, _ AgentConfigRequest) (AgentConfigView, error) {
	return AgentConfigView{}, notImplemented("AgentConfig")
}

// Doctor returns a not_implemented error.
func (Unimplemented) Doctor(_ context.Context, _ ProjectRequest) (DoctorReport, error) {
	return DoctorReport{}, notImplemented("Doctor")
}

// Changes returns a not_implemented error.
func (Unimplemented) Changes(_ context.Context, _ ChangesRequest) (ChangeSet, error) {
	return ChangeSet{}, notImplemented("Changes")
}

// ImportContract returns a not_implemented error.
func (Unimplemented) ImportContract(_ context.Context, _ ContractRequest) (ContractInfo, error) {
	return ContractInfo{}, notImplemented("ImportContract")
}

// CompareContract returns a not_implemented error.
func (Unimplemented) CompareContract(_ context.Context, _ ContractRequest) (ContractReport, error) {
	return ContractReport{}, notImplemented("CompareContract")
}

// RemoveContract returns a not_implemented error.
func (Unimplemented) RemoveContract(_ context.Context, _ ProjectRequest) error {
	return notImplemented("RemoveContract")
}
