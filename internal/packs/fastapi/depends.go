package fastapi

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// reached is a project function that runs for an operation before or as the
// handler, with the places that attach it.
type reached struct {
	fn    *def
	chain []knowledge.SourceRef
}

// dependency reads what Depends(target) brings to an operation.
func (a *analysis) dependency(r *route, s *scope, target expr, chain []knowledge.SourceRef, sig *signature, depth int) {
	c := a.code
	external := func(name string) {
		a.gap(knowledge.GapExternalType, name, s.file, target.node,
			"This dependency comes from a library; what it reads and returns is not known.")
	}
	unresolved := func() {
		a.gap(knowledge.GapDynamicDispatch, target.node.Text(), s.file, target.node,
			"This dependency cannot be resolved.")
	}
	scheme := func(name, class string, built *def, call expr, declared ...knowledge.SourceRef) {
		// A scheme that does not refuse requests without credentials protects nothing.
		v, set := call.arg("auto_error")
		optional := set && v.text == "False"
		refs := slices.Clip(chain)
		if len(chain) > 1 {
			refs = append(refs, declared...)
		}
		sig.auth = append(sig.auth, authUse{scheme: name, refs: refs, class: class, overridden: c.answersItself(built), optional: optional})
	}
	name := target
	if target.kind == exprCall {
		name = *target.base
	}
	if name.kind != exprName {
		if !target.zero() {
			unresolved()
		}
		return
	}
	d, ok := c.denote(s, name.text)
	if !ok {
		if fn := c.callable(s, name, 0); fn != nil {
			a.function(r, fn, chain, sig, depth)
			return
		}
		unresolved()
		return
	}
	if found, class, is := c.schemeClass(d); is {
		scheme(found, class, d, target)
		a.schemeCall(d, chain, sig)
		return
	}
	switch d.kind {
	case defLibrary:
		if last(d.name) == "OAuth2PasswordRequestForm" || last(d.name) == "OAuth2PasswordRequestFormStrict" {
			a.passwordForm(s, target, chain, sig)
			return
		}
		external(name.text)
	case defFunction:
		if target.kind != exprCall {
			a.function(r, d, chain, sig, depth)
			return
		}
		// A factory: what it returns is the dependency, not its own parameters.
		if inner := c.returnedFunction(s, d, target); inner != nil {
			a.function(r, inner, chain, sig, depth)
		} else if class := c.returned(d, 0); class != nil {
			a.method(r, class, "__call__", chain, sig, depth)
		} else {
			unresolved()
		}
	case defClass:
		if target.kind == exprCall {
			a.method(r, d, "__call__", chain, sig, depth)
			return
		}
		a.classDependency(r, d, chain, sig, depth)
	case defVariable:
		value := d.value()
		if value.kind != exprCall || value.base.kind != exprName {
			if value.kind == exprName {
				a.dependency(r, d.scope, value, chain, sig, depth+1)
				return
			}
			unresolved()
			return
		}
		callee, ok := c.denote(d.scope, value.base.text)
		switch {
		case !ok:
			unresolved()
		case callee.kind == defClass:
			if found, class, is := c.schemeClass(callee); is {
				scheme(found, class, callee, value, a.ix.Ref(d.file, d.node, d.name))
				return
			}
			a.method(r, callee, "__call__", chain, sig, depth)
		case callee.kind == defFunction:
			if inner := c.returnedFunction(d.scope, callee, value); inner != nil {
				a.function(r, inner, chain, sig, depth)
				return
			}
			unresolved()
		default:
			if found, class, is := c.schemeClass(callee); is {
				scheme(found, class, callee, value, a.ix.Ref(d.file, d.node, d.name))
				return
			}
			external(name.text)
		}
	default:
		unresolved()
	}
}

// returnedFunction returns the function a factory returns for a call. A choice
// between two is followed when a boolean argument or its default decides it.
func (c *code) returnedFunction(at *scope, factory *def, call expr) *def {
	s := factory.scope.child(factory.node, factory.owner)
	var out *def
	walkBody(factory.node.Field("body"), func(n nodeT) {
		if n.Kind() != "return_statement" || len(namedChildren(n)) != 1 {
			return
		}
		value := namedChildren(n)[0]
		if x := namedChildren(value); value.Kind() == "conditional_expression" && len(x) == 3 {
			holds, known := c.boolean(at, factory, call, x[1].Text())
			switch {
			case !known:
				return
			case holds:
				value = x[0]
			default:
				value = x[2]
			}
		}
		if d, ok := c.denote(s, value.Text()); ok && d.kind == defFunction {
			out = d
		}
	})
	return out
}

// boolean returns the value of a parameter of a factory in one call.
func (c *code) boolean(at *scope, factory *def, call expr, name string) (bool, bool) {
	for i, p := range parameters(factory.node) {
		if p.name != name {
			continue
		}
		value, ok := call.argAt(i, name)
		if !ok {
			value = p.value
		}
		if value.kind == exprName {
			value, _, _ = c.constant(at, value.text)
		}
		return value.text == "True", value.kind == exprBool
	}
	return false, false
}

func (a *analysis) function(r *route, fn *def, chain []knowledge.SourceRef, sig *signature, depth int) {
	if depth >= maxDepth {
		a.gap(knowledge.GapLimitReached, fn.symbol(), fn.file, fn.node, "Dependencies are nested too deeply.")
		return
	}
	if sig.stack[fn.key()] {
		return
	}
	sig.stack[fn.key()] = true
	defer delete(sig.stack, fn.key())
	a.parametersOf(r, fn, chain, sig, depth+1)
	sig.reached = append(sig.reached, reached{fn: fn, chain: chain})
}

func (a *analysis) method(r *route, class *def, name string, chain []knowledge.SourceRef, sig *signature, depth int) {
	if m, ok := a.code.member(class, name, 0); ok && m.kind == defFunction {
		a.function(r, m, chain, sig, depth)
	}
}

func (a *analysis) classDependency(r *route, class *def, chain []knowledge.SourceRef, sig *signature, depth int) {
	if !a.code.isModel(class) {
		a.method(r, class, "__init__", chain, sig, depth)
		return
	}
	for _, f := range a.code.shapeOf(class, nil, false, 0).fields {
		sig.add(input{name: f.declared, wire: f.name, location: "query", t: f.t, required: f.required,
			rules: f.t.rules, file: f.class.file, symbol: f.class.name, node: f.node, at: f.at, links: chain})
	}
}

// passwordForm is the form FastAPI declares for the OAuth2 password flow.
func (a *analysis) passwordForm(s *scope, target expr, chain []knowledge.SourceRef, sig *signature) {
	for _, name := range []string{"username", "password"} {
		sig.add(input{name: name, wire: name, location: "body", t: scalar("string"), required: true,
			embed: true, file: s.file, symbol: "OAuth2PasswordRequestForm", node: target.node, links: chain})
	}
}

// schemeCall follows the "__call__" a project scheme overrides.
func (a *analysis) schemeCall(class *def, chain []knowledge.SourceRef, sig *signature) {
	if class.kind != defClass {
		return
	}
	if m, ok := a.code.member(class, "__call__", 0); ok && m.kind == defFunction {
		sig.reached = append(sig.reached, reached{fn: m, chain: chain})
	}
}
