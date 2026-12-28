package spring

import (
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

const maxConstantDepth = 8

// constant finds the declaration a name or a "Type.NAME" access refers to.
func (a *analysis) constant(c *class, n syntax.Node) (*field, *class) {
	switch n.Kind() {
	case "identifier":
		if f, owner := a.fieldOf(c, n.Text()); f != nil {
			return f, owner
		}
		f, ok := a.idx.File(c.file)
		if !ok {
			return nil, nil
		}
		for _, imp := range f.Imports { // static imports
			if imp.Local == n.Text() || imp.Wildcard {
				if owner := a.classes[imp.Module]; owner != nil {
					if field, at := a.fieldOf(owner, n.Text()); field != nil {
						return field, at
					}
				}
			}
		}
	case "field_access":
		if owner := a.resolve(c.file, n.Field("object").Text()); owner != nil {
			return a.fieldOf(owner, n.Field("field").Text())
		}
	}
	return nil, nil
}

// text evaluates a constant string expression. The references cite the
// constants that were followed.
func (a *analysis) text(c *class, n syntax.Node, depth int) (string, []knowledge.SourceRef, bool) {
	if depth > maxConstantDepth {
		return "", nil, false
	}
	switch n.Kind() {
	case "string_literal":
		s := n.Text()
		if v, err := strconv.Unquote(s); err == nil {
			return v, nil, true
		}
		return strings.Trim(s, `"`), nil, true
	case "parenthesized_expression":
		if inner := n.NamedChildren(); len(inner) == 1 {
			return a.text(c, inner[0], depth+1)
		}
	case "binary_expression":
		left, lr, lok := a.text(c, n.Field("left"), depth+1)
		right, rr, rok := a.text(c, n.Field("right"), depth+1)
		return left + right, append(lr, rr...), lok && rok
	case "identifier", "field_access":
		f, owner := a.constant(c, n)
		if f == nil || !f.final || f.init.IsZero() {
			break
		}
		v, refs, ok := a.text(owner, f.init, depth+1)
		return v, append(refs, a.ref(owner.file, f.node, owner.short+"."+f.name)), ok
	case "decimal_integer_literal", "true", "false":
		return strings.TrimRight(strings.ReplaceAll(n.Text(), "_", ""), "lL"), nil, true
	case "unary_expression":
		if strings.HasPrefix(n.Text(), "-") {
			return n.Text(), nil, true
		}
	}
	return "", nil, false
}

var statusNames = map[string]int{
	"CONTINUE": 100, "SWITCHING_PROTOCOLS": 101, "OK": 200, "CREATED": 201, "ACCEPTED": 202,
	"NON_AUTHORITATIVE_INFORMATION": 203, "NO_CONTENT": 204, "RESET_CONTENT": 205, "PARTIAL_CONTENT": 206,
	"MULTI_STATUS": 207, "MOVED_PERMANENTLY": 301, "FOUND": 302, "MOVED_TEMPORARILY": 302, "SEE_OTHER": 303,
	"NOT_MODIFIED": 304, "TEMPORARY_REDIRECT": 307, "PERMANENT_REDIRECT": 308, "BAD_REQUEST": 400,
	"UNAUTHORIZED": 401, "PAYMENT_REQUIRED": 402, "FORBIDDEN": 403, "NOT_FOUND": 404, "METHOD_NOT_ALLOWED": 405,
	"NOT_ACCEPTABLE": 406, "REQUEST_TIMEOUT": 408, "CONFLICT": 409, "GONE": 410, "LENGTH_REQUIRED": 411,
	"PRECONDITION_FAILED": 412, "PAYLOAD_TOO_LARGE": 413, "CONTENT_TOO_LARGE": 413, "UNSUPPORTED_MEDIA_TYPE": 415,
	"EXPECTATION_FAILED": 417, "I_AM_A_TEAPOT": 418, "UNPROCESSABLE_ENTITY": 422, "UNPROCESSABLE_CONTENT": 422,
	"LOCKED": 423, "FAILED_DEPENDENCY": 424, "TOO_EARLY": 425, "UPGRADE_REQUIRED": 426,
	"PRECONDITION_REQUIRED": 428, "TOO_MANY_REQUESTS": 429, "INTERNAL_SERVER_ERROR": 500, "NOT_IMPLEMENTED": 501,
	"BAD_GATEWAY": 502, "SERVICE_UNAVAILABLE": 503, "GATEWAY_TIMEOUT": 504, "INSUFFICIENT_STORAGE": 507,
}

// status evaluates a constant HTTP status expression.
func (a *analysis) status(c *class, n syntax.Node) (int, bool) {
	switch n.Kind() {
	case "decimal_integer_literal":
		v, err := strconv.Atoi(n.Text())
		return v, err == nil && v >= 100 && v <= 599
	case "method_invocation":
		object := simpleName(n.Field("object").Text())
		args := n.Field("arguments").NamedChildren()
		if n.Field("name").Text() == "valueOf" && len(args) == 1 && strings.HasPrefix(object, "HttpStatus") {
			return a.status(c, args[0])
		}
		if n.Field("name").Text() == "value" {
			return a.status(c, n.Field("object"))
		}
	case "field_access", "identifier":
		if f, owner := a.constant(c, n); f != nil {
			if f.final && !f.init.IsZero() {
				return a.status(owner, f.init)
			}
			return 0, false
		}
		name := n.Text()
		if n.Kind() == "field_access" {
			object := simpleName(n.Field("object").Text())
			name = n.Field("field").Text()
			if object == "HttpServletResponse" {
				name = strings.TrimPrefix(name, "SC_")
			} else if object != "HttpStatus" {
				return 0, false
			}
		}
		v, ok := statusNames[name]
		return v, ok
	}
	return 0, false
}

var conditionByStatus = map[int]knowledge.Condition{
	400: knowledge.ConditionInvalidInput, 401: knowledge.ConditionUnauthenticated,
	403: knowledge.ConditionForbidden, 404: knowledge.ConditionNotFound, 409: knowledge.ConditionConflict,
}

// namedCondition is the fixed condition of a status; success for 2xx and 3xx.
func namedCondition(status int) (knowledge.Condition, bool) {
	if status < 400 {
		return knowledge.ConditionSuccess, true
	}
	c, ok := conditionByStatus[status]
	return c, ok
}
