package express

import "fmt"

// parameterAt is where a parameter is declared: the function, its position and, for
// a destructured parameter, the property.
type parameterAt struct {
	fn    node
	index int
	key   string
}

func placeOf(n node) (parameterAt, bool) {
	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		if !isFunction(p) {
			continue
		}
		for i, param := range parameters(p) {
			id, _, _ := pattern(param)
			if id.Kind() == "object_pattern" {
				if key := binding(id, n.Text()); key != "" {
					return parameterAt{p, i, key}, true
				}
			} else if id.Text() == n.Text() {
				return parameterAt{p, i, ""}, true
			}
		}
	}
	return parameterAt{}, false
}

// routerArgument reads an argument as a router, following the parameters it is
// handed down through.
func (a *analysis) routerArgument(files []*file, f *file, n node) value {
	v := a.eval(f, n, nil, 0)
	if v.kind == vUnknown && (n.Kind() == "identifier" || n.Kind() == "shorthand_property_identifier") {
		return a.fromCallers(files, f, n)
	}
	return v
}

// fromCallers binds a parameter of a registering function to the router its
// callers pass, when they all pass the same one.
func (a *analysis) fromCallers(files []*file, f *file, n node) value {
	at, ok := placeOf(n)
	if !ok {
		return unknown()
	}
	id := fmt.Sprintf("%s:%d:%d:%s", f.path, at.fn.Range().StartByte, at.index, at.key)
	if found, ok := a.callers[id]; ok {
		return found
	}
	a.callers[id] = unknown() // guards recursion
	found := a.passed(files, f, at)
	a.callers[id] = found
	return found
}

func (a *analysis) passed(files []*file, f *file, at parameterAt) value {
	var out value
	different := false
	for _, caller := range files {
		each(caller.root, func(c node) bool {
			if c.Kind() != "call_expression" || a.ctx.Err() != nil {
				return true
			}
			callee := c.Field("function")
			if k := callee.Kind(); k != "identifier" && k != "member_expression" {
				return true
			}
			args := arguments(c)
			if at.index >= len(args) {
				return true
			}
			v := a.eval(caller, callee, nil, 0)
			if v.kind != vFunc || v.file != f || v.node.Range() != at.fn.Range() {
				return true
			}
			argument := args[at.index]
			if at.key != "" {
				argument = property(argument, at.key)
			}
			got := a.routerArgument(files, caller, argument)
			if got.kind != vRouter {
				return true
			}
			different = different || out.kind == vRouter && out.router != got.router
			out = got
			return true
		})
	}
	if different {
		return unknown()
	}
	return out
}

// property returns the value node of a property of an object literal.
func property(object node, name string) node {
	for _, c := range object.NamedChildren() {
		switch {
		case c.Kind() == "pair" && c.Field("key").Text() == name:
			return c.Field("value")
		case c.Kind() == "shorthand_property_identifier" && c.Text() == name:
			return c
		}
	}
	return node{}
}
