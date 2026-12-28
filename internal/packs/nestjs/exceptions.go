package nestjs

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

var builtins = map[string]int{
	"BadRequestException": 400, "UnauthorizedException": 401, "ForbiddenException": 403, "NotFoundException": 404,
	"MethodNotAllowedException": 405, "NotAcceptableException": 406, "RequestTimeoutException": 408,
	"ConflictException": 409, "GoneException": 410, "PreconditionFailedException": 412,
	"PayloadTooLargeException": 413, "UnsupportedMediaTypeException": 415, "ImATeapotException": 418,
	"MisdirectedException": 421, "UnprocessableEntityException": 422, "InternalServerErrorException": 500,
	"NotImplementedException": 501, "BadGatewayException": 502, "ServiceUnavailableException": 503,
	"GatewayTimeoutException": 504, "HttpVersionNotSupportedException": 505,
}

const httpException = "HttpException"

func exceptionOf(status int) string {
	for name, s := range builtins {
		if s == status {
			return name
		}
	}
	return httpException
}

var conditions = map[int]knowledge.Condition{
	400: knowledge.ConditionInvalidInput, 401: knowledge.ConditionUnauthenticated, 403: knowledge.ConditionForbidden,
	404: knowledge.ConditionNotFound, 409: knowledge.ConditionConflict,
}

// raised is something that ends a request with an error.
type raised struct {
	name      string
	condition knowledge.Condition
	status    int
	known     bool
	keys      []string // the types a filter can catch it by
	at        knowledge.SourceRef
	evidence  []knowledge.Evidence // of the status when no filter changes it
	symbol    string
}

// thrown is a place that creates an exception.
type thrown struct {
	name  string
	class *class // nil for a built-in one
	args  []syntax.Node
	file  string
	ref   knowledge.SourceRef
	call  knowledge.SourceRef // the call that leads there; zero in the handler
}

// isException reports a type that ends a request when thrown.
func (a *analysis) isException(c *class) bool {
	lineage := a.lineage(c)
	top := lineage[len(lineage)-1]
	v := top.super()
	if v.IsZero() {
		return false
	}
	module, name := a.origin(top.file, v.Text())
	return name == "Error" || module == "@nestjs/common" && (name == httpException || builtins[name] != 0)
}

// describeThrown works out the status of an exception and what catches it.
func (a *analysis) describeThrown(t thrown) raised {
	out := raised{name: t.name, at: t.ref, symbol: t.name}
	base, args, file := t.name, t.args, t.file
	if t.class != nil {
		out.name = a.schemaName(t.class)
		lineage := a.lineage(t.class)
		for _, c := range lineage {
			out.keys = append(out.keys, "p:"+c.qualified)
		}
		top := lineage[len(lineage)-1]
		_, base = a.origin(top.file, top.super().Text())
		args, file = a.superArgs(top), top.file
		for _, c := range lineage {
			if _, overridden := a.ownMethod(c, "getStatus"); overridden {
				base = ""
			}
		}
	}
	switch {
	case builtins[base] != 0:
		out.status, out.known = builtins[base], true
		out.keys = append(out.keys, base, httpException, "Error")
	case base == httpException:
		if len(args) > 1 {
			out.status, out.known = a.status(file, args[1], nil)
		}
		out.keys = append(out.keys, httpException, "Error")
	default:
		out.keys = append(out.keys, "Error")
	}
	out.condition = knowledge.ExceptionCondition(out.name)
	if named, ok := conditions[out.status]; ok && t.class == nil {
		out.condition = named
	}
	links := []knowledge.SourceRef{t.ref, t.call}
	if t.class != nil {
		links = append(links, a.ref(t.class.file, t.class.node.Field("name"), t.class.name))
	}
	out.evidence = chain(links...)
	return out
}

func (a *analysis) ownMethod(c *class, name string) (member, bool) {
	all := a.members(c, "method_definition")
	i := slices.IndexFunc(all, func(m member) bool { return m.name == name })
	if i < 0 {
		return member{}, false
	}
	return all[i], true
}

// superArgs returns what the constructor passes to the library class.
func (a *analysis) superArgs(c *class) []syntax.Node {
	m, ok := a.ownMethod(c, "constructor")
	if !ok {
		return nil
	}
	var out []syntax.Node
	visit(m.node.Field("body"), func(n syntax.Node) bool {
		if n.Kind() == "call_expression" && n.Field("function").Kind() == "super" {
			out = arguments(n)
		}
		return out == nil
	})
	return out
}

// exception emits the outcome of one exception the operation can reach.
func (a *analysis) exception(r route, operation string, t thrown) {
	a.raise(r, operation, a.describeThrown(t))
}

// raise emits what a request that ends this way answers, through the filters.
func (a *analysis) raise(r route, operation string, x raised) {
	if f, found := a.filterFor(r, x.keys); found {
		if f.class == nil {
			a.unsupported(f.name, "What this exception filter answers is not read.", operation, f.ref)
			return
		}
		sites, at, ok := a.filterStatuses(f.class, x)
		if !ok {
			a.unsupported(f.class.name+".catch", "The status of this filter is computed at run time.", operation, at)
			return
		}
		for _, s := range sites {
			if x.known && s.status == x.status {
				continue
			}
			a.outcome(operation, knowledge.ExceptionCondition(x.name), s.status, chain(x.at, at, s.ref)...)
		}
		if len(sites) > 0 && !slices.ContainsFunc(sites, func(s site) bool { return x.known && s.status == x.status }) {
			return
		}
	}
	if !x.known {
		a.unsupported(x.symbol, "No filter or type states the status of this exception.", operation, x.at)
		return
	}
	a.outcome(operation, x.condition, x.status, x.evidence...)
}

func (a *analysis) outcome(operation string, condition knowledge.Condition, status int, evidence ...knowledge.Evidence) {
	a.fact(knowledge.KindOutcome, operation, "", knowledge.Value{Condition: condition, Status: status}, evidence...)
}
