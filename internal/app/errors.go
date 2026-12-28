package app

// The stable error codes.
const (
	CodeNotImplemented   = "not_implemented"
	CodeInvalidInput     = "invalid_input"
	CodeValidationFailed = "validation_failed"
	CodeNotFound         = "not_found"
	CodeProjectNotFound  = "project_not_found"
	CodeAlreadyExists    = "already_exists"
	CodeConflict         = "conflict" // changed since it was read
	CodeOutsideProject   = "outside_project"
	CodeBlockedByPolicy  = "blocked_by_policy"
	CodeUnreachable      = "unreachable"
	CodeApprovalRequired = "approval_required"
	CodeApprovalExpired  = "approval_expired"
	CodeConsentRequired  = "consent_required"
	CodeAgentUnavailable = "agent_unavailable"
	CodeNewerDatabase    = "newer_database"
	CodeBusy             = "busy"
	CodeCancelled        = "cancelled"
	CodeInternal         = "internal"
)

// Error is what reaches a surface: a stable code, a message and a next step.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
}

// Error returns the code and the message.
func (e Error) Error() string {
	if e.Message == "" {
		return e.Code
	}
	return e.Code + ": " + e.Message
}

// Is matches any Error with the same code, so that errors.Is(err,
// Error{Code: CodeNotFound}) works through wrapping.
func (e Error) Is(target error) bool {
	other, ok := target.(Error)
	return ok && other.Code == e.Code
}
