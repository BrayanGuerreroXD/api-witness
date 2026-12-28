package fastapi

import "strings"

// routersOf returns the router objects an expression may name.
func (c *code) routersOf(col *collection, s *scope, e expr, depth int) []*router {
	if depth > maxDepth {
		return nil
	}
	if e.kind == exprCall && e.base.kind == exprName {
		return c.returnedRouters(col, s, e.base.text, depth)
	}
	if e.kind != exprName {
		return nil
	}
	if rest, self := strings.CutPrefix(e.text, "self."); self {
		if class := s.enclosingClass(); class != nil {
			if r, ok := col.fields[fieldKey(class, rest)]; ok {
				return []*router{r}
			}
		}
	}
	d, ok := c.denote(s, e.text)
	if !ok {
		return nil
	}
	switch d.kind {
	case defVariable:
		if r, ok := col.byKey[d.key()]; ok {
			return []*router{r}
		}
		return c.routersOf(col, d.scope, d.value(), depth+1)
	case defParam:
		return c.boundRouters(col, d, depth)
	}
	return nil
}

// returnedRouters follows a factory of the project.
func (c *code) returnedRouters(col *collection, s *scope, name string, depth int) []*router {
	d, ok := c.denote(s, name)
	if !ok || d.kind != defFunction {
		return nil
	}
	inner := d.scope.child(d.node, d.owner)
	var out []*router
	walkBody(d.node.Field("body"), func(n nodeT) {
		if n.Kind() != "return_statement" {
			return
		}
		for _, value := range namedChildren(n) {
			out = append(out, c.routersOf(col, inner, convert(value), depth+1)...)
		}
	})
	return out
}

// boundRouters resolves a parameter through the calls of its function. An
// application parameter nobody passes is an application of its own.
func (c *code) boundRouters(col *collection, p *def, depth int) []*router {
	fn := p.scope.fn
	name := fn.Field("name").Text()
	params := parameters(fn)
	var out []*router
	for _, site := range col.calls[name] {
		d, ok := c.denote(site.scope, site.call.base.text)
		if !ok || d.kind != defFunction || d.key() != (key{p.file, fn.Range().StartByte}) {
			continue
		}
		for i, param := range params {
			if param.name != p.name {
				continue
			}
			if arg, ok := site.call.argAt(i, param.name); ok {
				out = append(out, c.routersOf(col, site.scope, arg, depth+1)...)
			}
		}
	}
	if len(out) > 0 {
		return out
	}
	if r, ok := col.byKey[p.key()]; ok {
		return []*router{r}
	}
	for _, param := range params {
		if param.name != p.name || param.annotation.kind != exprName {
			continue
		}
		if d, ok := c.denote(p.scope, param.annotation.text); ok && libraryName(d, framework) == "FastAPI" {
			r := &router{isApp: true, name: p.name, at: p.node, file: p.file, scope: p.scope}
			col.byKey[p.key()], col.routers = r, append(col.routers, r)
			return []*router{r}
		}
	}
	return nil
}

// walkBody visits the statements of a function, without nested declarations.
func walkBody(n nodeT, visit func(nodeT)) {
	for _, c := range namedChildren(n) {
		switch c.Kind() {
		case "function_definition", "class_definition", "decorated_definition":
			continue
		}
		visit(c)
		walkBody(c, visit)
	}
}

// conditions marks the registrations of a file that an "if" surrounds.
func (c *code) conditions(out *collection, root nodeT, file string) {
	for _, reg := range out.regs {
		if reg.scope.file != file || reg.when != nil {
			continue
		}
		for n := reg.node.Parent(); !n.IsZero() && n.Kind() != "function_definition"; n = n.Parent() {
			if n.Kind() == "if_statement" {
				reg.when = &condition{file: file, node: n.Field("condition")}
				break
			}
		}
	}
}
