package fastapi

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

var markers = []string{"Query", "Path", "Header", "Cookie", "Body", "Form", "File", "Depends", "Security"}

// marker returns the name of a FastAPI parameter function a call uses.
func (c *code) marker(s *scope, e expr) string {
	if e.kind != exprCall || e.base.kind != exprName {
		return ""
	}
	d, ok := c.denote(s, e.base.text)
	if !ok {
		return ""
	}
	if name := libraryName(d, framework); slices.Contains(markers, name) {
		return name
	}
	return ""
}

func (c *code) isDepends(s *scope, e expr) bool {
	m := c.marker(s, e)
	return m == "Depends" || m == "Security"
}

// input is one value an operation reads from the request.
type input struct {
	name, wire, location string
	t                    typeInfo
	required, embed      bool
	rules                []rule
	file, symbol         string
	node, at             nodeT // the parameter and its annotation
	links                []knowledge.SourceRef
}

// rejectable reports whether FastAPI can refuse a request because of it.
func (in input) rejectable() bool {
	switch {
	case in.location == "body" || len(in.rules) > 0:
		return true
	case in.location != "path" && in.required:
		return true
	}
	return in.t.typ != "string" && in.t.typ != "unknown"
}

// signature is everything the handler and its dependencies declare.
type signature struct {
	inputs  []input
	auth    []authUse
	reached []reached
	stack   map[key]bool
}

func (sig *signature) add(in input) {
	for _, have := range sig.inputs {
		if have.location == in.location && have.wire == in.wire {
			return
		}
	}
	sig.inputs = append(sig.inputs, in)
}

// parametersOf reads the parameters of a handler or dependency. chain is the
// places that attach it, outermost first.
func (a *analysis) parametersOf(r *route, fn *def, chain []knowledge.SourceRef, sig *signature, depth int) {
	s := fn.scope.child(fn.node, fn.owner)
	for i, p := range parameters(fn.node) {
		if i == 0 && fn.owner != nil && (p.name == "self" || p.name == "cls") {
			continue
		}
		a.parameter(r, fn, s, p, chain, sig, depth)
	}
}

func (a *analysis) parameter(r *route, fn *def, s *scope, p parameter, chain []knowledge.SourceRef, sig *signature, depth int) {
	c := a.code
	t := scalar("unknown")
	if !p.annotation.zero() {
		t = c.typeOf(s, p.annotation, nil, 0)
	}
	var mark metadata
	kind := ""
	for _, m := range t.meta {
		if name := c.marker(m.s, m.e); name != "" {
			mark, kind = m, name
		}
	}
	value, inDefault := p.value, false
	if name := c.marker(s, value); name != "" {
		mark, kind, inDefault = metadata{value, s}, name, true
	}
	here := a.ix.Ref(fn.file, p.node, fn.symbol())
	if kind == "Depends" || kind == "Security" {
		target, ok := mark.e.argAt(0, "dependency")
		scope := mark.s
		if !ok {
			target, scope = p.annotation, s
			if target.kind == exprSubscript && last(target.base.text) == "Annotated" && len(target.args) > 0 {
				target = target.args[0]
			}
			if t.plain != nil {
				a.classDependency(r, t.plain, append(slices.Clip(chain), here), sig, depth)
				return
			}
		}
		a.dependency(r, scope, target, append(slices.Clip(chain), here), sig, depth)
		return
	}
	if t.kind == kindSpecial {
		return
	}
	in := input{name: p.name, wire: p.name, t: t, file: fn.file, symbol: fn.symbol(),
		node: p.node, at: p.node.Field("type"), links: chain}
	switch {
	case kind == "Query":
		in.location = "query"
	case kind == "Path":
		in.location = "path"
	case kind == "Header":
		in.location = "header"
	case kind == "Cookie":
		in.location = "cookie"
	case kind == "Body" || kind == "Form" || kind == "File":
		in.location = "body"
	case strings.Contains(r.path, "{"+p.name+"}"):
		in.location = "path"
	case t.kind == kindExternal:
		a.gap(knowledge.GapExternalType, t.external, fn.file, p.node,
			"The type of this parameter comes from a library; where it is read from is not known.")
		return
	case t.kind == kindPlain:
		a.gap(knowledge.GapUnsupportedSyntax, t.display, fn.file, p.node,
			"This parameter has a type that cannot be read.")
		return
	case t.kind == kindScalar:
		in.location = "query"
	default:
		in.location = "body"
	}
	in.required = value.zero() || value.kind == exprEllipsis
	in.rules = t.rules
	if kind != "" {
		a.applyMarker(&in, mark, kind, inDefault)
	}
	if in.location == "header" {
		v, ok := mark.e.arg("convert_underscores")
		if (!ok || v.text != "False") && in.wire == p.name {
			in.wire = strings.ReplaceAll(in.wire, "_", "-")
		}
		in.wire = strings.ToLower(in.wire)
	}
	in.required = in.required || in.location == "path"
	// A model read from the query, headers or cookies is one input per field.
	if in.location != "body" && in.location != "path" && t.kind == kindModel {
		for _, f := range c.shapeOf(t.plain, nil, false, 0).fields {
			x := in
			x.name, x.wire, x.t, x.required, x.rules = f.declared, f.name, f.t, f.required, f.t.rules
			x.file, x.symbol, x.node, x.at = f.class.file, f.class.name, f.node, f.at
			x.links = append(slices.Clip(chain), here)
			sig.add(x)
		}
		return
	}
	sig.add(in)
}

// applyMarker adds what Query, Path, Header, Body and their relatives say.
func (a *analysis) applyMarker(in *input, mark metadata, kind string, inDefault bool) {
	if inDefault {
		v, ok := mark.e.argAt(0, "default")
		in.required = !ok || v.kind == exprEllipsis
	}
	if _, ok := mark.e.arg("default_factory"); ok {
		in.required = false
	}
	for _, name := range []string{"alias", "validation_alias"} {
		if v, ok := mark.e.arg(name); ok {
			if text, readable := a.code.text(mark.s, v, 0); readable {
				in.wire = text
				break
			}
		}
	}
	if v, ok := mark.e.arg("embed"); ok && kind == "Body" {
		in.embed = v.text == "True"
	}
	in.rules = append(slices.Clip(in.rules), a.code.keywordConstraints(mark.s, mark.e)...)
}
