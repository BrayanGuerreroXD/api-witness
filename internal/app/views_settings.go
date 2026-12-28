package app

import (
	"encoding/json"
	"time"
)

// AgentStatus says whether an agent can be launched.
type AgentStatus struct {
	Name      string `json:"name"`
	Installed bool   `json:"installed"`
	Version   string `json:"version,omitempty"`
	Tested    bool   `json:"tested"`
	Message   string `json:"message,omitempty"` // how to enable it
	// MCPOnly says ApiWitness will not launch this agent; Message says why.
	MCPOnly bool `json:"mcp_only,omitempty"`
	// Billing says who pays for a run of an agent that can be launched.
	Billing string `json:"billing,omitempty"`
	// Blocked says why the billing setting forbids launching it.
	Blocked string `json:"blocked,omitempty"`
}

// ConsentRequest names an agent for a project.
type ConsentRequest struct {
	ProjectID string `json:"project_id"`
	Agent     string `json:"agent"`
}

// ConsentView says what the user is asked to accept before the first use.
type ConsentView struct {
	Agent    string `json:"agent"`
	Accepted bool   `json:"accepted"`
	Notice   string `json:"notice"`
	// Billing says who pays for a run; empty when nothing can be launched.
	Billing string `json:"billing,omitempty"`
	// Blocked says why the billing setting forbids a run.
	Blocked string `json:"blocked,omitempty"`
}

// InvestigateRequest sends one gap to an agent.
type InvestigateRequest struct {
	ProjectID string `json:"project_id"`
	GapID     string `json:"gap_id"`
	Agent     string `json:"agent"`
	Model     string `json:"model,omitempty"` // empty uses the agent's default
}

// InvestigationView is the result of one investigation.
type InvestigationView struct {
	ID     string      `json:"id"`
	GapID  string      `json:"gap_id"`
	Agent  string      `json:"agent"`
	Result TraceResult `json:"result"`
	Usage  string      `json:"usage,omitempty"` // only as reported by the agent
	// NoAnswer says the agent submitted no trace, so nothing was rejected.
	NoAnswer bool `json:"no_answer,omitempty"`
	// AgentWords is the last text of an agent whose trace was not accepted,
	// masked and at most 500 characters. It is untrusted and never a fact.
	AgentWords string `json:"agent_words,omitempty"`
	// CannotShow is the reason the agent gave why the repository cannot show
	// what the gap asks. It is its word, like AgentWords.
	CannotShow string `json:"cannot_show,omitempty"`
}

// SubmitTraceRequest hands a trace to the checker.
type SubmitTraceRequest struct {
	ProjectID string          `json:"project_id"`
	Trace     json.RawMessage `json:"trace"` // matches schemas/trace.v1.json
	Agent     string          `json:"agent"`
	Model     string          `json:"model"`
}

// CheckFailure is one reason a trace was rejected.
type CheckFailure struct {
	Check   string `json:"check"`          // requirement id, such as IN-3
	Step    int    `json:"step,omitempty"` // one-based; zero for the whole trace
	Message string `json:"message"`
}

// TraceResult says whether a trace was accepted.
type TraceResult struct {
	Accepted     bool           `json:"accepted"`
	TraceID      string         `json:"trace_id,omitempty"`
	FactIDs      []string       `json:"fact_ids,omitempty"`
	Failures     []CheckFailure `json:"failures,omitempty"`
	AttemptsLeft int            `json:"attempts_left"`
}

// TraceRequest names a stored trace.
type TraceRequest struct {
	ProjectID string `json:"project_id"`
	TraceID   string `json:"trace_id"`
}

// TraceView is an accepted trace as shown to a person.
type TraceView struct {
	ID        string          `json:"id"`
	Agent     string          `json:"agent"`
	Model     string          `json:"model"`
	CreatedAt time.Time       `json:"created_at"`
	Trace     json.RawMessage `json:"trace"`
}

// SettingsView is the settings screen of a project.
type SettingsView struct {
	ScenarioFolder      ScenarioFolder    `json:"scenario_folder"`
	ExportsDir          string            `json:"exports_dir"`
	Exclude             []string          `json:"exclude,omitempty"`
	Environments        []EnvironmentView `json:"environments,omitempty"`
	HistoryMaxRuns      int               `json:"history_max_runs"`
	HistoryMaxDays      int               `json:"history_max_days"`
	AgentTimeoutSeconds int               `json:"agent_timeout_seconds"`
	AgentBilling        string            `json:"agent_billing"` // subscription or any
	Editor              string            `json:"editor,omitempty"`
	Theme               string            `json:"theme"` // system, light or dark
}

// UpdateSettingsRequest changes the fields that are set.
type UpdateSettingsRequest struct {
	ProjectID           string    `json:"project_id"`
	ExportsDir          *string   `json:"exports_dir,omitempty"`
	Exclude             *[]string `json:"exclude,omitempty"`
	HistoryMaxRuns      *int      `json:"history_max_runs,omitempty"`
	HistoryMaxDays      *int      `json:"history_max_days,omitempty"`
	AgentTimeoutSeconds *int      `json:"agent_timeout_seconds,omitempty"`
	AgentBilling        *string   `json:"agent_billing,omitempty"`
	Editor              *string   `json:"editor,omitempty"`
	Theme               *string   `json:"theme,omitempty"`
}

// ConfigRequest names a setting, such as scenarios-dir.
type ConfigRequest struct {
	ProjectID string `json:"project_id"`
	Key       string `json:"key"`
}

// SetConfigRequest changes one setting.
type SetConfigRequest struct {
	ProjectID string `json:"project_id"`
	Key       string `json:"key"`
	Value     string `json:"value"`
	Existing  string `json:"existing,omitempty"` // FolderMove or FolderKeep, for scenarios-dir
}

// ConfigEntry is one setting and where its value comes from.
type ConfigEntry struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source,omitempty"`
}

// AuthView is how requests authenticate. Secret fields hold references, env:NAME
// or keyring:name, never values.
type AuthView struct {
	Type     string `json:"type"` // none, bearer, basic or api_key
	Token    string `json:"token,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Header   string `json:"header,omitempty"`
	Query    string `json:"query,omitempty"`
	Value    string `json:"value,omitempty"`
}

// EnvironmentView is one target of runs.
type EnvironmentView struct {
	Name             string   `json:"name"`
	BaseURL          string   `json:"base_url"`
	Auth             AuthView `json:"auth"`
	AllowNonLoopback bool     `json:"allow_non_loopback,omitempty"`
	AllowUnattended  bool     `json:"allow_unattended,omitempty"`
	FollowRedirects  bool     `json:"follow_redirects,omitempty"`
	// Vars are the values of {{env.name}}: literals or secret references.
	Vars map[string]string `json:"vars,omitempty"`
}

// EnvironmentRequest names an environment.
type EnvironmentRequest struct {
	ProjectID string `json:"project_id"`
	Name      string `json:"name"`
}

// SaveEnvironmentRequest adds or replaces an environment.
type SaveEnvironmentRequest struct {
	ProjectID   string          `json:"project_id"`
	Environment EnvironmentView `json:"environment"`
}

// SetSecretRequest stores a secret under a keyring name. It is never logged.
type SetSecretRequest struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// AgentConfigRequest asks for an agent's MCP configuration.
type AgentConfigRequest struct {
	ProjectID string `json:"project_id"`
	Agent     string `json:"agent"`
	Write     bool   `json:"write,omitempty"`
}

// AgentConfigView is the configuration and, if written, the file.
type AgentConfigView struct {
	Content string `json:"content"`
	Path    string `json:"path,omitempty"`
	Written bool   `json:"written"`
	// Stored is the program the file starts now, "" when it connects none.
	Stored string `json:"stored,omitempty"`
	// StoredMissing says that this program no longer exists.
	StoredMissing bool `json:"stored_missing,omitempty"`
}

// DoctorCheck is one diagnosis.
type DoctorCheck struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Detail  string `json:"detail,omitempty"`
	NextFix string `json:"next_fix,omitempty"`
}

// DoctorReport is the result of the diagnosis.
type DoctorReport struct {
	Version string        `json:"version"`
	Checks  []DoctorCheck `json:"checks"`
}

// ChangesRequest asks for changes after SinceID in a project.
type ChangesRequest struct {
	ProjectID string `json:"project_id"`
	SinceID   int64  `json:"since_id"`
}

// Change says that something under a topic changed.
type Change struct {
	ID    int64     `json:"id"`
	Topic string    `json:"topic"`
	At    time.Time `json:"at"`
}

// ChangeSet is the changes and the id to ask from next.
type ChangeSet struct {
	Changes []Change `json:"changes,omitempty"`
	LastID  int64    `json:"last_id"`
}
