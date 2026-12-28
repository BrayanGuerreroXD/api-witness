package nestjs

import (
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// value is what an expression is known to hold.
type value struct {
	text    string
	known   bool
	setting string // the environment can change the value; text is its default
}

// text computes a string or number. locals are the variables of the function
// the expression is in.
func (a *analysis) text(file string, n syntax.Node, locals map[string]syntax.Node, depth int) value {
	n = unwrap(n)
	// Constants built from several copies of each other grow without bound.
	if a.steps++; a.steps > maxSteps {
		a.limited("constants", "Constants are computed up to a limit; the rest are unknown.", "", a.ref(file, n, "constants"))
		return value{}
	}
	if depth > maxDepth {
		return value{}
	}
	out := a.evaluate(file, n, locals, depth)
	if len(out.text) > maxText || len(out.setting) > maxText {
		return value{}
	}
	return out
}

func (a *analysis) evaluate(file string, n syntax.Node, locals map[string]syntax.Node, depth int) value {
	switch n.Kind() {
	case "string":
		return value{text: unquote(n.Text()), known: true}
	case "number":
		return value{text: n.Text(), known: true}
	case "template_string":
		out := value{known: true}
		for _, c := range n.NamedChildren() {
			switch c.Kind() {
			case "template_substitution":
				part := value{}
				if inner := c.NamedChildren(); len(inner) > 0 {
					part = a.text(file, inner[0], locals, depth+1)
				}
				out.text, out.known = out.text+part.text, out.known && part.known
				if part.setting != "" {
					out.setting = part.setting
				}
			default:
				out.text += c.Text()
			}
		}
		return out
	case "binary_expression":
		left, right := n.Field("left"), n.Field("right")
		operator := n.Field("operator").Text()
		l := a.text(file, left, locals, depth+1)
		r := a.text(file, right, locals, depth+1)
		switch {
		case operator == "+" && l.known && r.known:
			return value{text: l.text + r.text, known: true, setting: l.setting + r.setting}
		case operator == "||" || operator == "??":
			if l.setting == "" || l.known {
				return l
			}
			return value{text: r.text, known: r.known, setting: l.setting}
		}
		return value{}
	case "identifier", "shorthand_property_identifier":
		name := n.Text()
		if v, ok := locals[name]; ok {
			return a.text(file, v, locals, depth+1)
		}
		if at, v, ok := a.constant(file, name); ok {
			return a.text(at, v, nil, depth+1)
		}
		return value{setting: ""}
	case "member_expression":
		return a.memberText(file, n, locals, depth)
	case "call_expression":
		return a.settingCall(file, n, locals, depth)
	}
	return value{}
}

// memberText reads "process.env.X", "HttpStatus.X", enum members and the
// properties of constant objects.
func (a *analysis) memberText(file string, n syntax.Node, locals map[string]syntax.Node, depth int) value {
	object, name := n.Field("object"), n.Field("property").Text()
	if object.Text() == "process.env" {
		return value{setting: name}
	}
	if module, exported := a.origin(file, object.Text()); exported == "HttpStatus" && module == "@nestjs/common" {
		status, ok := httpStatus[name]
		return value{text: strconv.Itoa(status), known: ok}
	}
	if s, ok := a.idx.Resolve(file, n.Text()); ok && s.Kind == reader.KindConstant && s.Node.Kind() != "variable_declarator" {
		if v := s.Node.Field("value"); !v.IsZero() {
			return a.text(s.File, v, nil, depth+1)
		}
		return value{}
	}
	if at, v, ok := a.constant(file, object.Text()); ok {
		if literal := unwrap(v); literal.Kind() == "object" {
			if p, _ := property(literal, name); !p.IsZero() {
				return a.text(at, p, nil, depth+1)
			}
		}
	}
	if c := a.resolve(file, object.Text()); c != nil {
		for _, f := range a.members(c, "public_field_definition") {
			if f.name == name && hasToken(f.node, "static") {
				return a.text(c.file, f.node.Field("value"), nil, depth+1)
			}
		}
	}
	return value{}
}

// settingCall reads "config.get('X', 'default')".
func (a *analysis) settingCall(file string, n syntax.Node, locals map[string]syntax.Node, depth int) value {
	fn := callee(n)
	method := fn.Field("property").Text()
	args := arguments(n)
	if (method != "get" && method != "getOrThrow") || len(args) == 0 ||
		!strings.Contains(strings.ToLower(fn.Field("object").Text()), "config") {
		return value{}
	}
	key := a.text(file, args[0], locals, depth+1)
	if !key.known {
		return value{}
	}
	if v, found := a.configured(key.text, depth); found && (v.known || len(args) < 2 || args[1].Kind() == "object") {
		return v
	} else if found && v.setting != "" {
		key.text = v.setting
	}
	out := value{setting: key.text}
	if len(args) > 1 && args[1].Kind() != "object" {
		v := a.text(file, args[1], locals, depth+1)
		out.text, out.known = v.text, v.known
	}
	return out
}

// constant returns the value of a constant of the project.
func (a *analysis) constant(file, name string) (string, syntax.Node, bool) {
	s, ok := a.idx.Resolve(file, name)
	if !ok || s.Kind != reader.KindConstant || s.Node.Kind() != "variable_declarator" {
		return "", syntax.Node{}, false
	}
	return s.File, s.Node.Field("value"), true
}

// status computes an HTTP status.
func (a *analysis) status(file string, n syntax.Node, locals map[string]syntax.Node) (int, bool) {
	v := a.text(file, n, locals, 0)
	status, err := strconv.Atoi(v.text)
	return status, v.known && v.setting == "" && err == nil && status >= 100 && status < 600
}

// symbolOf names an expression that could not be computed.
func symbolOf(v value, n syntax.Node) string {
	if v.setting != "" {
		return v.setting
	}
	return strings.Join(strings.Fields(n.Text()), "")
}

var httpStatus = map[string]int{
	"CONTINUE": 100, "OK": 200, "CREATED": 201, "ACCEPTED": 202, "NON_AUTHORITATIVE_INFORMATION": 203,
	"NO_CONTENT": 204, "RESET_CONTENT": 205, "PARTIAL_CONTENT": 206, "MOVED_PERMANENTLY": 301, "FOUND": 302,
	"SEE_OTHER": 303, "NOT_MODIFIED": 304, "TEMPORARY_REDIRECT": 307, "PERMANENT_REDIRECT": 308,
	"BAD_REQUEST": 400, "UNAUTHORIZED": 401, "PAYMENT_REQUIRED": 402, "FORBIDDEN": 403, "NOT_FOUND": 404,
	"METHOD_NOT_ALLOWED": 405, "NOT_ACCEPTABLE": 406, "REQUEST_TIMEOUT": 408, "CONFLICT": 409, "GONE": 410,
	"LENGTH_REQUIRED": 411, "PRECONDITION_FAILED": 412, "PAYLOAD_TOO_LARGE": 413, "UNSUPPORTED_MEDIA_TYPE": 415,
	"I_AM_A_TEAPOT": 418, "MISDIRECTED": 421, "UNPROCESSABLE_ENTITY": 422, "FAILED_DEPENDENCY": 424,
	"PRECONDITION_REQUIRED": 428, "TOO_MANY_REQUESTS": 429, "INTERNAL_SERVER_ERROR": 500, "NOT_IMPLEMENTED": 501,
	"BAD_GATEWAY": 502, "SERVICE_UNAVAILABLE": 503, "GATEWAY_TIMEOUT": 504, "HTTP_VERSION_NOT_SUPPORTED": 505,
}
