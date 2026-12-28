package nestjs

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
)

func compareRefs(x, y knowledge.SourceRef) int {
	return cmp.Or(cmp.Compare(x.Path, y.Path), cmp.Compare(x.StartLine, y.StartLine))
}

// outcomes emits the statuses and the response of an operation.
func (a *analysis) outcomes(r route, operation string, in input, w *walk) {
	for _, use := range in.pipes {
		a.pipeOutcome(r, operation, use)
	}
	for _, t := range w.thrown {
		a.exception(r, operation, t)
	}
	a.success(r, operation, in)
	if !in.ownsReply {
		a.response(r, operation)
	}
}

func (a *analysis) success(r route, operation string, in input) {
	symbol, file := r.method.symbol(), r.method.owner.file
	at := a.ref(file, r.method.node.Field("name"), symbol)
	if in.ownsReply {
		a.unsupported(symbol, "The handler writes the response itself; its status is not read.", operation, at)
		return
	}
	if in.passed != "" && setsStatus(r.method.node.Field("body"), in.passed) {
		a.unsupported(symbol, "The handler sets the status on the response object.", operation, at)
		return
	}
	stated := func(d decorator, n syntax.Node) {
		status, ok := a.status(file, n, nil)
		ref := a.ref(file, d.node, symbol)
		if !ok || status >= 400 {
			a.unsupported(symbol, "The status is computed at run time.", operation, ref)
			return
		}
		a.outcome(operation, knowledge.ConditionSuccess, status, sourceEvidence(ref))
	}
	if d, ok := r.decorators.find("Redirect"); ok {
		if n := d.arg(1); !n.IsZero() {
			stated(d, n)
			return
		}
		a.outcome(operation, knowledge.ConditionSuccess, 302, sourceEvidence(a.ref(file, d.node, symbol)))
		return
	}
	if d, ok := r.decorators.find("HttpCode"); ok {
		stated(d, d.arg(0))
		return
	}
	rule, status := ruleDefaultStatus, 200
	if r.verb == "Post" {
		rule, status = rulePostStatus, 201
	}
	a.outcome(operation, knowledge.ConditionSuccess, status, a.ruleEvidence(rule, r.mapping))
}

func setsStatus(body syntax.Node, response string) bool {
	found := false
	visit(body, func(n syntax.Node) bool {
		if n.Kind() == "call_expression" {
			fn := n.Field("function")
			name := fn.Field("property").Text()
			found = found || fn.Field("object").Text() == response &&
				(name == "status" || name == "code" || name == "sendStatus" || name == "redirect")
		}
		return !found
	})
	return found
}

var mapping = regexp.MustCompile(`\bmap\s*\(`)

// mapper returns an interceptor of the project that rewrites responses.
func (a *analysis) mapper(r route) (component, bool) {
	list := append(append([]component{}, a.app.interceptors...), a.graph.interceptors...)
	list = append(list, a.applied(r, "UseInterceptors")...)
	for _, c := range list {
		if c.class == nil {
			continue
		}
		if m, ok := a.method(c.class, "intercept"); ok && mapping.MatchString(m.node.Text()) {
			return c, true
		}
	}
	return component{}, false
}

// serialized reports that responses go through ClassSerializerInterceptor.
func (a *analysis) serialized() bool {
	return slices.ContainsFunc(append(append([]component{}, a.app.interceptors...), a.graph.interceptors...),
		func(c component) bool { return strings.HasPrefix(c.name, "ClassSerializerInterceptor") })
}

// response emits the schema of a successful response.
func (a *analysis) response(r route, operation string) {
	m := r.method
	file, symbol := m.owner.file, m.symbol()
	n := m.node.Field("return_type")
	ref := a.ref(file, n, symbol)
	t := scalar(typeVoid)
	var links []knowledge.SourceRef
	switch {
	case !n.IsZero():
		t = a.typeOf(file, annotation(n), a.envOf(r), 0)
		links = []knowledge.SourceRef{ref}
	case returnsValue(m.node.Field("body")):
		t = scalar(typeUnknown)
		if inferred, from, declared := a.inferred(r); declared != (knowledge.SourceRef{}) {
			t, ref, links = inferred, from, []knowledge.SourceRef{from, declared}
		} else {
			ref = a.ref(file, m.node.Field("name"), symbol)
		}
	}
	if t.kind == typeVoid {
		return
	}
	if c, ok := a.mapper(r); ok {
		a.gap(knowledge.GapUnsupportedSyntax, c.name+".intercept",
			"An interceptor rewrites the response, so its shape is not described.", operation, c.ref)
		return
	}
	inner := t
	if t.elem != nil {
		inner = t.elem
	}
	if inner.external != "" {
		a.gap(knowledge.GapExternalType, inner.external, "The type "+inner.external+" is not declared in the project.", operation, ref)
		return
	}
	if inner.kind == typeUnknown {
		a.gap(knowledge.GapUnsupportedSyntax, r.controller.class.name, "The type of the response is not stated.", operation,
			a.ref(r.controller.class.file, r.controller.class.node.Field("name"), r.controller.class.name))
		return
	}
	value := knowledge.Value{Condition: knowledge.ConditionSuccess, Type: a.neutral(t), Schema: a.schemaOf(t), Enum: enumOf(t)}
	a.fact(knowledge.KindResponseSchema, operation, "", value, chain(links...)...)
	a.schema(t, operation, ref, 0)
}

// envOf binds the type parameters of a base controller.
func (a *analysis) envOf(r route) map[string]*rtype {
	env := map[string]*rtype{}
	for _, c := range a.lineage(r.controller.class) {
		if c == r.method.owner {
			break
		}
		parent := a.parent(c)
		if parent == nil {
			break
		}
		args := childOf(childOf(c.node, "class_heritage"), "extends_clause").Field("type_arguments").NamedChildren()
		bound := map[string]*rtype{}
		for i, p := range childrenOfKind(parent.node.Field("type_parameters"), "type_parameter") {
			if i < len(args) {
				bound[p.Field("name").Text()] = a.typeOf(c.file, args[i], env, 0)
			}
		}
		env = bound
	}
	return env
}

// returns lists the values a function returns, leaving out nested functions.
func returns(body syntax.Node) []syntax.Node {
	var out []syntax.Node
	visit(body, func(n syntax.Node) bool {
		if n.Kind() == "return_statement" && len(n.NamedChildren()) > 0 {
			out = append(out, unwrap(n.NamedChildren()[0]))
		}
		return n.Kind() != "arrow_function" && n.Kind() != "function_expression"
	})
	return out
}

func returnsValue(body syntax.Node) bool { return len(returns(body)) > 0 }

// inferred reads the type of a handler that returns what a component answers.
func (a *analysis) inferred(r route) (*rtype, knowledge.SourceRef, knowledge.SourceRef) {
	none := knowledge.SourceRef{}
	values := returns(r.method.node.Field("body"))
	if len(values) != 1 || values[0].Kind() != "call_expression" {
		return nil, none, none
	}
	fn := values[0].Field("function")
	object := fn.Field("object")
	if object.Field("object").Kind() != "this" {
		return nil, none, none
	}
	d, ok := a.dependency(r.controller.class, object.Field("property").Text())
	if !ok {
		return nil, none, none
	}
	c := a.resolve(d.owner.file, d.typ.Text())
	if c == nil {
		return nil, none, none
	}
	if p, ok := a.graph.providers[c.qualified]; ok && p.class != nil {
		c = p.class
	}
	m, ok := a.method(c, fn.Field("property").Text())
	if !ok || m.node.Field("return_type").IsZero() {
		return nil, none, none
	}
	t := a.typeOf(m.owner.file, annotation(m.node.Field("return_type")), nil, 0)
	return t, a.ref(r.method.owner.file, values[0], r.method.symbol()),
		a.ref(m.owner.file, m.node.Field("return_type"), m.symbol())
}
