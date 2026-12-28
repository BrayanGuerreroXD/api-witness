package express

import (
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// thrown is an error that leaves a function: thrown, passed to next, or raised
// by a schema.
type thrown struct {
	name    string
	classes []string // itself and its ancestors
	project bool     // a class of the project
	schema  bool     // a failed validation
	// status is what the error states; 0 with known means it states none.
	status    int
	known     bool
	ref       knowledge.SourceRef
	statusRef knowledge.SourceRef
	forwarded bool // passed to next, so async errors arrive too
	// numbers are the numeric properties the constructor of its class sets.
	numbers map[string]int
}

var statusNames = map[string]int{
	"BadRequest": 400, "Unauthorized": 401, "PaymentRequired": 402, "Forbidden": 403, "NotFound": 404,
	"MethodNotAllowed": 405, "Conflict": 409, "Gone": 410, "UnprocessableEntity": 422, "TooManyRequests": 429,
	"InternalServerError": 500, "NotImplemented": 501, "BadGateway": 502, "ServiceUnavailable": 503,
}

// statusConstant reads names such as StatusCodes.NOT_FOUND or HttpStatus.Created.
func statusConstant(n node) (int, bool) {
	if n.Kind() != "member_expression" || !strings.Contains(strings.ToLower(n.Field("object").Text()), "status") {
		return 0, false
	}
	return statusByName(n.Field("property").Text())
}

// statusByName reads a constant such as NOT_FOUND or Created.
func statusByName(constant string) (int, bool) {
	name := strings.ToUpper(strings.ReplaceAll(constant, "_", ""))
	for known, status := range statusNames {
		if strings.ToUpper(known) == name {
			return status, true
		}
	}
	switch name {
	case "OK":
		return 200, true
	case "CREATED":
		return 201, true
	case "NOCONTENT":
		return 204, true
	}
	return 0, false
}

func (w *walker) throw(f frame, expr, at node, forwarded bool) {
	t, ok := w.r.a.errorOf(f.f, expr, f.env)
	if !ok {
		return
	}
	t.forwarded = forwarded
	t.ref = w.r.a.line(f.f, at, f.symbol)
	if t.statusRef == (knowledge.SourceRef{}) {
		t.statusRef = t.ref
	}
	// What a middleware passes on after validating is invalid input.
	if forwarded && w.validated && !w.final {
		t.project, t.schema = false, true
	}
	*f.sink = append(*f.sink, t)
}

// errorOf describes the error an expression builds. A rethrown catch parameter
// is not a new error.
func (a *analysis) errorOf(f *file, n node, e env) (thrown, bool) {
	switch n.Kind() {
	case "new_expression":
		class := a.eval(f, n.Field("constructor"), e, 0)
		name := n.Field("constructor").Text()
		if class.kind == vClass {
			out := thrown{name: class.text, project: true}
			var args []value
			for _, arg := range arguments(n) {
				args = append(args, a.eval(f, arg, e, 0))
			}
			a.classStatus(class, args, &out, 0)
			return out, true
		}
		if status, ok := statusNames[shortName(class.text)]; ok && class.kind == vLib {
			return thrown{name: shortName(class.text), classes: []string{shortName(class.text), "HttpError", "Error"}, status: status, known: true}, true
		}
		return thrown{name: name, classes: []string{name, "Error"}, known: name == "Error"}, true
	case "call_expression":
		callee := a.eval(f, n.Field("function"), e, 0)
		args := arguments(n)
		if callee.kind == vLib && strings.HasPrefix(callee.text, "http-errors") {
			out := thrown{name: "HttpError", classes: []string{"HttpError", "Error"}}
			if status, ok := statusNames[shortName(callee.text)]; ok {
				out.status, out.known = status, true
			} else if len(args) > 0 {
				out.status, out.known = a.eval(f, args[0], e, 0).number()
			}
			return out, true
		}
		if callee.kind == vFunc {
			body := callee.node.Field("body")
			if body.Kind() == "statement_block" {
				body = returned(body)
			}
			if body.Kind() == "new_expression" {
				return a.errorOf(callee.file, body, callee.env)
			}
		}
		return thrown{name: "Error", classes: []string{"Error"}}, true
	case "object":
		v := a.eval(f, n, e, 0)
		out := thrown{name: "object"}
		for _, key := range []string{"status", "statusCode"} {
			if status, ok := a.member(v, key, 0).number(); ok {
				out.status, out.known = status, true
			}
		}
		return out, true
	case "identifier":
		for p := n.Parent(); !p.IsZero(); p = p.Parent() {
			if p.Kind() == "catch_clause" && p.Field("parameter").Text() == n.Text() || isFunction(p) && (isParameter(p, n.Text()) || len(parameters(p)) == 4) {
				return thrown{}, false
			}
		}
		return thrown{name: "Error", classes: []string{"Error"}}, true
	}
	return thrown{}, false
}

func isParameter(fn node, name string) bool {
	return slices.ContainsFunc(parameters(fn), func(p node) bool {
		id, _, _ := pattern(p)
		return id.Text() == name
	})
}

// classStatus reads the status a project error class carries, following its
// constructor and those it extends.
func (a *analysis) classStatus(class value, args []value, out *thrown, depth int) {
	if depth > maxCallDepth {
		return
	}
	if depth == 0 {
		out.known = true
	}
	out.classes = append(out.classes, class.text)
	bound := env{}
	var constructor node
	set := func(name string, v value, at node) {
		if n, ok := v.number(); ok && n >= 100 && n < 600 {
			if out.numbers == nil {
				out.numbers = map[string]int{}
			}
			if _, set := out.numbers[name]; !set {
				out.numbers[name] = n
				if out.statusRef == (knowledge.SourceRef{}) {
					out.statusRef = a.line(class.file, at, class.text)
				}
			}
		}
		if (name != "status" && name != "statusCode") || out.status != 0 {
			return
		}
		status, ok := v.number()
		if !ok {
			out.known = false
			return
		}
		out.status, out.known = status, true
		out.statusRef = a.line(class.file, at, class.text)
	}
	for _, c := range class.node.Field("body").NamedChildren() {
		name := c.Field("name")
		if name.IsZero() {
			name = c.Field("property")
		}
		switch {
		case c.Kind() == "method_definition" && name.Text() == "constructor":
			constructor = c
		case !c.Field("value").IsZero():
			set(name.Text(), a.eval(class.file, c.Field("value"), nil, 0), c)
		}
	}
	for i, p := range parameters(constructor) {
		id, fallback, _ := pattern(p)
		var v value
		if i < len(args) {
			v = args[i]
		} else if !fallback.IsZero() {
			v = a.eval(class.file, fallback, nil, 0)
		}
		bound[id.Text()] = v
		if !child(p, "accessibility_modifier", "readonly").IsZero() {
			set(id.Text(), v, p)
		}
	}
	var superArgs []value
	forwarded := constructor.IsZero()
	each(constructor.Field("body"), func(n node) bool {
		switch {
		case n.Kind() == "assignment_expression":
			if name, ok := strings.CutPrefix(n.Field("left").Text(), "this."); ok {
				set(name, a.eval(class.file, n.Field("right"), bound, 0), n)
			}
		case n.Kind() == "call_expression" && n.Field("function").Text() == "super":
			for _, arg := range arguments(n) {
				superArgs = append(superArgs, a.eval(class.file, arg, bound, 0))
			}
		}
		return true
	})
	if forwarded {
		superArgs = args
	}
	for _, heritage := range child(class.node, "class_heritage").NamedChildren() {
		name := superName(heritage)
		parent := a.eval(class.file, name, nil, 0)
		if parent.kind == vClass {
			a.classStatus(parent, superArgs, out, depth+1)
			return
		}
		out.classes = append(out.classes, name.Text())
		if name.Text() != "Error" && out.status == 0 {
			out.known = false // a library class may carry a status
		}
	}
}

// is reports whether the error is an instance of a class.
func (t thrown) is(class string) bool { return slices.Contains(t.classes, class) }

func (t thrown) condition(status int) (knowledge.Condition, bool) {
	switch {
	case t.project:
		return knowledge.ExceptionCondition(t.name), true
	case t.schema:
		return knowledge.ConditionInvalidInput, true
	}
	return namedCondition(status)
}
