package fastapi

import (
	"regexp"
	"strconv"
)

// text evaluates a string that the source states: a literal, a constant of the
// project, the default of a setting or a concatenation of them.
func (c *code) text(s *scope, e expr, depth int) (string, bool) {
	if depth > maxDepth {
		return "", false
	}
	var v constantValue
	ok := false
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
		v, ok = c.valueNamed(s, e.text)
	case exprAttr:
		v, ok = c.attribute(s, e)
	}
	if !ok {
		return "", false
	}
	out, ok := c.text(v.s, v.e, depth+1)
	if ok {
		c.use(v, s, e, out)
	}
	return out, ok
}

// constant returns the value of a named constant and the scope to read it in.
// Settings are not constants.
func (c *code) constant(s *scope, name string) (expr, *scope, bool) {
	v, ok := c.valueNamed(s, name)
	if !ok || v.from != nil {
		return expr{}, nil, false
	}
	return v.e, v.s, true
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
		return c.namedStatus(s, e, depth)
	case e.kind == exprAttr:
		return c.namedStatus(s, e, depth)
	}
	return 0, false
}

func (c *code) namedStatus(s *scope, e expr, depth int) (int, bool) {
	var v constantValue
	ok := false
	if e.kind == exprName {
		v, ok = c.valueNamed(s, e.text)
	} else {
		v, ok = c.attribute(s, e)
	}
	if !ok {
		return 0, false
	}
	n, ok := c.status(v.s, v.e, depth+1)
	if ok {
		c.use(v, s, e, strconv.Itoa(n))
	}
	return n, ok
}
