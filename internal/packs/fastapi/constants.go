package fastapi

import (
	"regexp"
	"strconv"
)

// text evaluates a string that the source states: a literal, a constant of the
// project or a concatenation of them. A setting that the environment can
// change is not stated.
func (c *code) text(s *scope, e expr, depth int) (string, bool) {
	if depth > maxDepth {
		return "", false
	}
	switch e.kind {
	case exprString:
		return e.text, true
	case exprConcat:
		out := ""
		for _, part := range e.args {
			v, ok := c.text(s, part, depth+1)
			if !ok {
				return "", false
			}
			out += v
		}
		return out, true
	case exprName:
		value, at, ok := c.constant(s, e.text)
		if !ok {
			return "", false
		}
		return c.text(at, value, depth+1)
	}
	return "", false
}

// constant returns the value of a named constant and the scope to read it in.
// Attributes of settings classes are not constants.
func (c *code) constant(s *scope, name string) (expr, *scope, bool) {
	d, ok := c.denote(s, name)
	if !ok || d.kind != defVariable {
		return expr{}, nil, false
	}
	if d.owner != nil {
		if _, settings := c.extends(d.owner, []string{"pydantic", "pydantic_settings"}, "BaseSettings"); settings {
			return expr{}, nil, false
		}
	}
	return d.value(), d.scope, true
}

var statusName = regexp.MustCompile(`^(?:HTTP|WS)_(\d{3})_`)

var httpStatus = map[string]int{
	"OK": 200, "CREATED": 201, "ACCEPTED": 202, "NO_CONTENT": 204, "MOVED_PERMANENTLY": 301,
	"FOUND": 302, "SEE_OTHER": 303, "TEMPORARY_REDIRECT": 307, "BAD_REQUEST": 400, "UNAUTHORIZED": 401,
	"PAYMENT_REQUIRED": 402, "FORBIDDEN": 403, "NOT_FOUND": 404, "METHOD_NOT_ALLOWED": 405,
	"NOT_ACCEPTABLE": 406, "CONFLICT": 409, "GONE": 410, "PRECONDITION_FAILED": 412,
	"UNSUPPORTED_MEDIA_TYPE": 415, "UNPROCESSABLE_ENTITY": 422, "UNPROCESSABLE_CONTENT": 422,
	"TOO_MANY_REQUESTS": 429, "INTERNAL_SERVER_ERROR": 500, "NOT_IMPLEMENTED": 501,
	"BAD_GATEWAY": 502, "SERVICE_UNAVAILABLE": 503,
}

// status evaluates a status code: a number, a "status.HTTP_201_CREATED" or
// "HTTPStatus.CREATED" constant, or a constant of the project.
func (c *code) status(s *scope, e expr, depth int) (int, bool) {
	switch {
	case depth > maxDepth:
	case e.kind == exprNumber:
		n, err := strconv.Atoi(e.text)
		return n, err == nil && n >= 100 && n <= 599
	case e.kind == exprName:
		if d, ok := c.denote(s, e.text); ok && d.kind == defLibrary {
			if m := statusName.FindStringSubmatch(last(d.name)); m != nil {
				n, err := strconv.Atoi(m[1])
				return n, err == nil
			}
			n, ok := httpStatus[last(d.name)]
			return n, ok
		}
		if value, at, ok := c.constant(s, e.text); ok {
			return c.status(at, value, depth+1)
		}
	}
	return 0, false
}
