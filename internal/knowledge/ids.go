package knowledge

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
)

// OperationID returns the identifier of an operation, such as
// "POST /api/users".
func OperationID(method, path string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return strings.ToUpper(method) + " " + path
}

// FactID builds the readable, stable identifier of a fact (KM-1) from its
// kind, operation, subject and, where several values are possible, the value.
// It never uses line numbers. Examples:
//
//	outcome:POST /api/users:success:201
//	constraint:CreateUserRequest.name:not_blank
//	response_schema:POST /api/users:success
//	parameter:GET /api/users/{id}:path.id
//
// operation is empty for facts that belong to a schema or component rather
// than to one operation. For outcomes and response schemas the condition of
// the value takes the place of the subject.
func FactID(kind FactKind, operation, subject string, value Value) string {
	parts := []string{string(kind)}
	add := func(s string) {
		if s != "" {
			parts = append(parts, s)
		}
	}
	add(operation)
	switch kind {
	case KindOperation:
		if operation == "" {
			add(OperationID(value.Method, value.Path))
		}
	case KindOutcome:
		add(string(value.Condition))
		if value.Status != 0 {
			add(strconv.Itoa(value.Status))
		}
	case KindResponseSchema:
		add(string(value.Condition))
	case KindParameter:
		if subject == "" && value.Name != "" {
			subject = value.Location + "." + value.Name
		}
		add(subject)
	case KindConstraint:
		add(subject)
		add(value.Rule)
	case KindCall:
		add(subject)
		add(value.To)
	case KindAuth:
		add(subject)
		add(value.Scheme)
	default:
		add(subject)
	}
	return strings.Join(parts, ":")
}

// GapID builds a short stable identifier for a gap, such as "gap-7f3a09c1". It
// ignores line numbers.
func GapID(reason GapReason, operation, symbol, path string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{string(reason), operation, symbol, path}, "\x00")))
	return "gap-" + hex.EncodeToString(sum[:4])
}

// HashSnippet hashes source lines. Line endings, trailing spaces and trailing
// empty lines do not change the result.
func HashSnippet(snippet string) string {
	snippet = strings.ReplaceAll(snippet, "\r\n", "\n")
	lines := strings.Split(strings.ReplaceAll(snippet, "\r", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	normalised := strings.TrimRight(strings.Join(lines, "\n"), "\n")
	sum := sha256.Sum256([]byte(normalised))
	return "sha256:" + hex.EncodeToString(sum[:])
}
