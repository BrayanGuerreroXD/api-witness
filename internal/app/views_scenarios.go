package app

// ListScenariosRequest lists approved files, drafts or both.
type ListScenariosRequest struct {
	ProjectID  string `json:"project_id"`
	DraftsOnly bool   `json:"drafts_only,omitempty"`
	PageRequest
}

// ScenarioRequest names a scenario by id.
type ScenarioRequest struct {
	ProjectID  string `json:"project_id"`
	ScenarioID string `json:"scenario_id"`
	Draft      bool   `json:"draft,omitempty"`
}

// ApproveDraftRequest approves the content a person read.
type ApproveDraftRequest struct {
	ProjectID  string `json:"project_id"`
	ScenarioID string `json:"scenario_id"`
	// Hash is that of the file as it was shown (ScenarioView.Hash). A file
	// that differs by now is not approved.
	Hash string `json:"hash"`
}

// ScenarioSummary is one row of the scenario list.
type ScenarioSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	File      string `json:"file"`
	CreatedBy string `json:"created_by,omitempty"`
	Draft     bool   `json:"draft"`
	// Approved is false for an agent scenario that needs approval before an
	// agent may request a run.
	Approved bool   `json:"approved"`
	Problem  string `json:"problem,omitempty"` // why the file cannot be read
}

// ScenarioView is a scenario with its file text and validation.
type ScenarioView struct {
	ScenarioSummary
	Scenario Scenario         `json:"scenario"`
	YAML     string           `json:"yaml"`
	Hash     string           `json:"hash"` // of the file as read
	Report   ValidationReport `json:"report"`
}

// NewScenarioRequest asks for a starting scenario.
type NewScenarioRequest struct {
	ProjectID  string   `json:"project_id"`
	Name       string   `json:"name"`
	Operations []string `json:"operations,omitempty"`
}

// ScenarioContent is a scenario given either as a structure or as file text.
// Exactly one of the two is set.
type ScenarioContent struct {
	Scenario *Scenario `json:"scenario,omitempty"`
	YAML     string    `json:"yaml,omitempty"`
}

// ValidateScenarioRequest validates content, or a stored scenario when the
// content is empty.
type ValidateScenarioRequest struct {
	ProjectID  string `json:"project_id"`
	ScenarioID string `json:"scenario_id,omitempty"`
	ScenarioContent
}

// SaveScenarioRequest writes a scenario file.
type SaveScenarioRequest struct {
	ProjectID string `json:"project_id"`
	ScenarioContent
	ExpectedHash     string `json:"expected_hash,omitempty"` // empty for a new file
	AllowCommentLoss bool   `json:"allow_comment_loss,omitempty"`
}

// SaveDraftRequest stores a scenario submitted by an agent.
type SaveDraftRequest struct {
	ProjectID string `json:"project_id"`
	ScenarioContent
	CreatedBy string `json:"created_by"`
}

// Issue is one validation finding.
type Issue struct {
	Severity   string `json:"severity"` // error or warning
	Code       string `json:"code"`
	StepID     string `json:"step_id,omitempty"`
	Path       string `json:"path,omitempty"` // place in the file, such as steps[0].assert[1]
	Line       int    `json:"line,omitempty"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion,omitempty"`
}

// AssertionLabel is the computed label of one assertion.
type AssertionLabel struct {
	StepID   string `json:"step_id"`
	Index    int    `json:"index"` // zero-based position in the step
	Label    Label  `json:"label"`
	Evidence string `json:"evidence,omitempty"` // cited fact id
}

// ValidationReport is the result of validating a scenario.
type ValidationReport struct {
	Valid  bool             `json:"valid"`
	Issues []Issue          `json:"issues,omitempty"`
	Labels []AssertionLabel `json:"labels,omitempty"`
	// CommentsLost says that saving would not keep all written comments.
	CommentsLost bool `json:"comments_lost,omitempty"`
}

// ScenarioFolder is the folder in use and the rule that selected it.
type ScenarioFolder struct {
	Dir    string `json:"dir"`
	Source string `json:"source"` // flag, environment, project or default
	Files  int    `json:"files"`
}

// The choices for existing files when the folder changes.
const (
	FolderMove = "move"
	FolderKeep = "keep"
)

// SetScenarioFolderRequest changes the folder of a project.
type SetScenarioFolderRequest struct {
	ProjectID string `json:"project_id"`
	Dir       string `json:"dir"`
	Existing  string `json:"existing,omitempty"` // FolderMove or FolderKeep; required when files exist
}
