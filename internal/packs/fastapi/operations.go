package fastapi

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// operation emits every fact of one operation.
func (a *analysis) operation(r *route, routers []*router) {
	operation := knowledge.OperationID(r.method, r.path)
	a.current, a.memo = operation, map[key]outcome{}
	defer func() { a.current = "" }()

	declared := sources(a.ix.Ref(r.file, r.node, r.handler.symbol()))
	if len(declared) == 0 {
		return
	}
	declared[0].Parts = r.parts
	a.fact(knowledge.KindOperation, operation, "", knowledge.Value{Method: r.method, Path: r.path}, declared...)

	a.assumeSettings(operation, r.settings)
	a.assumeConditions(operation, r.conditions)
	a.assumeRootPaths(operation)
	mark := len(a.code.used)
	defer func() { a.assumeSettings(operation, a.code.used[mark:]) }()

	sig := &signature{stack: map[key]bool{}}
	for _, d := range r.deps {
		if target, ok := d.e.argAt(0, "dependency"); ok {
			a.dependency(r, d.s, target, []knowledge.SourceRef{d.where}, sig, 0)
		}
	}
	a.viewDependencies(r, sig)
	a.parametersOf(r, r.handler, nil, sig, 0)

	table := a.handlersOf(r.app, routers)
	for _, u := range sig.auth {
		if !u.optional {
			a.missingCredentials(operation, u, table)
		}
	}
	if trigger, ok := a.inputFacts(r, operation, sig.inputs); ok {
		a.invalidInput(r, operation, trigger, table)
	}
	var raised []exception
	for _, dep := range sig.reached {
		for _, x := range a.follow(dep.fn, map[key]bool{}, 0).raised {
			for _, ref := range slices.Backward(dep.chain) {
				x.calls = append(slices.Clip(x.calls), ref)
			}
			raised = append(raised, x)
		}
	}
	// A dependency that refuses the request makes an optional scheme required.
	refused := slices.ContainsFunc(raised, func(x exception) bool { return x.status == 401 })
	for i := range sig.auth {
		sig.auth[i].optional = sig.auth[i].optional && !refused
	}
	a.authFacts(operation, sig.auth)
	raised = append(raised, a.follow(r.handler, map[key]bool{}, 0).raised...)
	for _, x := range raised {
		a.raisedOutcome(operation, x, table)
	}
	a.success(r, operation)
	a.responseSchema(r, operation)
}

// inputFacts emits the parameters of an operation. It returns the input that
// makes FastAPI able to reject a request, if any: the body, else the first
// parameter of the handler that can be rejected, else one of a dependency.
func (a *analysis) inputFacts(r *route, operation string, inputs []input) (input, bool) {
	var bodies []input
	for _, in := range inputs {
		if in.location == "body" {
			bodies = append(bodies, in)
			continue
		}
		subject := in.location + "." + in.wire
		required, nullable := in.required, in.t.nullable
		value := knowledge.Value{Location: in.location, Name: in.wire, Required: &required, Nullable: &nullable}
		valueType(in.t.typ, &value)
		a.fact(knowledge.KindParameter, operation, subject, value, a.inputEvidence(in)...)
		a.constraints(operation, subject, in.file, in.symbol, in.at, in.rules)
	}
	a.bodyFacts(r, operation, bodies)
	if len(bodies) > 0 {
		return bodies[0], true
	}
	var found *input
	for _, in := range inputs {
		if in.rejectable() && (found == nil || len(found.links) > 0 && len(in.links) == 0) {
			found = &in
		}
	}
	if found == nil {
		return input{}, false
	}
	return *found, true
}

func (a *analysis) inputEvidence(in input) []knowledge.Evidence {
	return sources(append([]knowledge.SourceRef{a.ix.Ref(in.file, in.node, in.symbol)}, in.links...)...)
}

// bodyFacts emits the request body. Several parameters, form fields and
// embedded ones make one object, named as FastAPI names it.
func (a *analysis) bodyFacts(r *route, operation string, bodies []input) {
	if len(bodies) == 0 {
		return
	}
	first := bodies[0]
	form := first.t.kind == kindFile || first.embed
	for _, in := range bodies {
		form = form || a.isForm(r, in)
	}
	required := slices.ContainsFunc(bodies, func(in input) bool { return in.required })
	value := knowledge.Value{Location: "body", Required: &required}
	if len(bodies) == 1 && !form {
		value.Name = first.wire
		valueType(first.t.typ, &value)
		if first.t.external != "" {
			value.Schema, value.Type = externalType(first.t)
		}
		a.fact(knowledge.KindParameter, operation, "body", value, a.inputEvidence(first)...)
		a.constraints(operation, "body", first.file, first.symbol, first.at, first.rules)
		return
	}
	name := "Body_" + strings.ReplaceAll(r.handler.symbol(), ".", "_")
	if owner, taken := a.bodies[name]; taken && owner != r.handler.key() {
		name += fmt.Sprintf("_%d", r.handler.node.Range().StartByte)
	}
	a.bodies[name] = r.handler.key()
	value.Schema = name
	a.fact(knowledge.KindParameter, operation, "body", value, a.inputEvidence(first)...)
	for _, in := range bodies {
		subject := name + "." + in.wire
		required, nullable := in.required, in.t.nullable
		field := knowledge.Value{Name: in.wire, Required: &required, Nullable: &nullable}
		valueType(in.t.typ, &field)
		a.fact(knowledge.KindSchemaField, "", subject, field, a.inputEvidence(in)...)
		a.constraints("", subject, in.file, in.symbol, in.at, in.rules)
	}
}

// isForm reports whether a body parameter is declared with Form or File.
func (a *analysis) isForm(r *route, in input) bool {
	if in.t.kind == kindFile {
		return true
	}
	text := in.node.Text()
	return strings.Contains(text, "Form(") || strings.Contains(text, "File(")
}

// Extract reads the routes of the project and describes each one.
func (p *Pack) Extract(ctx context.Context, idx *readerIndex, fws []knowledge.Framework) (knowledge.Extraction, error) {
	a := &analysis{
		code: newCode(idx), ix: idx, modules: fws, rules: p.rules, gapIDs: map[string]bool{},
		flows: map[key]*flow{}, bodies: map[string]key{}, calls: map[callKey]bool{}, deferred: map[string][]deferredGap{},
		assumptions: map[string]*assumption{},
	}
	a.code.schemas, a.code.names = map[string]*schema{}, map[string]string{}
	a.code.v1 = pydanticOne(ctx, idx)
	a.exact = exactVersions(ctx, idx)
	routes := a.routes()
	var apps []*router
	for _, r := range routes {
		if r.app != nil && !slices.Contains(apps, r.app) {
			apps = append(apps, r.app)
		}
	}
	for _, r := range routes {
		if err := ctx.Err(); err != nil {
			return knowledge.Extraction{}, fmt.Errorf("extract fastapi: %w", err)
		}
		a.operation(r, apps)
	}
	a.describeSchemas()
	a.schemaGaps()
	a.assumptionGaps()
	// A project that uses the framework and yields nothing must say so.
	if len(routes) == 0 && len(a.gaps) == 0 && len(fws) > 0 {
		e := fws[0].Evidence
		a.addGap(knowledge.Gap{Reason: knowledge.GapUnsupportedSyntax, Symbol: framework, Source: e,
			Message: "This project uses FastAPI but no route of it could be read."}, e.Path)
	}
	return knowledge.Extraction{Facts: a.facts, Gaps: a.gaps}, nil
}
