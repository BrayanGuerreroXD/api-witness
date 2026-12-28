package express

import (
	"regexp"
	"strings"
)

// injected is a service of the project that a container hands out.
const injected = "container-service"

var asyncWrappers = []string{"express-async-handler", "express-async-wrap", "express-promise-router"}

var optionalToken = regexp.MustCompile(`credentialsRequired\s*:\s*false`)

// call reads what a call expression returns.
func (a *analysis) call(f *file, n node, e env, depth int) value {
	fn, args := n.Field("function"), arguments(n)
	if fn.Text() == "require" && len(args) == 1 {
		spec := literal(args[0])
		if target := a.module(f, spec); target != nil {
			return a.imported(f, spec, "default", depth+1)
		}
		if strings.HasPrefix(spec, ".") || spec == "" {
			return unknown()
		}
		return lib(spec)
	}
	if fn.Kind() == "member_expression" {
		property := fn.Field("property").Text()
		object := a.eval(f, fn.Field("object"), e, depth+1)
		switch {
		case property == "bind" && object.kind == vFunc:
			return object
		case object.kind == vSchema:
			return value{kind: vSchema, file: f, node: n, env: e}
		case object.kind == vRouter:
			return object // registrations chain
		}
	}
	callee := a.eval(f, fn, e, depth+1)
	switch callee.kind {
	case vLib:
		return a.libCall(f, n, callee.text, args, e, depth)
	case vSchema: // "z.object(...)" where a member of the library was evaluated
		return value{kind: vSchema, file: f, node: n, env: e}
	case vFunc:
		return a.apply(f, callee, args, e, depth)
	}
	return unknown()
}

func (a *analysis) libCall(f *file, n node, name string, args []node, e env, depth int) value {
	switch {
	case strings.HasPrefix(name, "express-jwt") && optionalToken.MatchString(n.Text()):
		return lib("optional-token()")
	case strings.HasSuffix(name, "Container.get") && len(args) == 1 && args[0].Kind() == "identifier":
		return lib(injected)
	case name == "express" || name == "express.Router" || name == "express-promise-router":
		return value{kind: vRouter, router: a.routerAt(f, n, name == "express")}
	case isSchemaLib(name):
		return value{kind: vSchema, file: f, node: n, env: e}
	}
	// A wrapper of a library around a function of the project.
	for _, w := range asyncWrappers {
		if (name == w || strings.HasPrefix(name, w+".")) && len(args) == 1 {
			if inner := a.eval(f, args[0], e, depth+1); inner.kind == vFunc {
				inner.wrapped = true
				return inner
			}
		}
	}
	return lib(name + "()")
}

// apply evaluates a function of the project: the value it returns with its
// parameters bound to the arguments.
func (a *analysis) apply(f *file, fn value, args []node, e env, depth int) value {
	bound := env{}
	for k, v := range fn.env {
		bound[k] = v
	}
	var functions []value
	for i, p := range parameters(fn.node) {
		id, _, _ := pattern(p)
		if id.Kind() == "rest_pattern" {
			if i >= len(args) {
				for _, name := range id.NamedChildren() {
					bound[name.Text()] = value{kind: vArray}
				}
			}
			continue
		}
		if i >= len(args) || id.Kind() != "identifier" {
			continue
		}
		v := a.eval(f, args[i], e, depth+1)
		bound[id.Text()] = v
		if v.kind == vFunc {
			functions = append(functions, v)
		}
	}
	body := fn.node.Field("body")
	result := body
	if body.Kind() == "statement_block" {
		result = returned(body)
	}
	out := a.eval(fn.file, result, bound, depth+1)
	// A wrapper returns a function that calls the one it was given.
	if out.kind == vFunc && len(functions) == 1 && len(args) == 1 && calls(out.node, bound) {
		inner := functions[0]
		inner.wrapped = strings.Contains(out.node.Text(), "next")
		return inner
	}
	if out.kind == vFunc && out.text == "" {
		out.text = fn.text
	}
	return out
}

// calls reports whether a function calls one of the functions bound to it.
func calls(fn node, bound env) bool {
	found := false
	each(fn, func(n node) bool {
		if n.Kind() == "call_expression" && bound[n.Field("function").Text()].kind == vFunc {
			found = true
		}
		return !found
	})
	return found
}

// returned is the expression of the first return of a block, not of the
// functions inside it.
func returned(body node) node {
	var out node
	each(body, func(n node) bool {
		if !out.IsZero() || isFunction(n) {
			return false
		}
		if n.Kind() == "return_statement" {
			if parts := n.NamedChildren(); len(parts) > 0 {
				out = parts[0]
			}
		}
		return true
	})
	return out
}
