package fastapi

import (
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
)

var verbs = map[string]string{
	"get": "GET", "post": "POST", "put": "PUT", "delete": "DELETE",
	"patch": "PATCH", "options": "OPTIONS", "head": "HEAD", "trace": "TRACE",
}

// router is one FastAPI or APIRouter object.
type router struct {
	isApp  bool
	name   string
	at     syntax.Node // where it is created
	file   string
	scope  *scope
	call   expr // the constructor call
	regs   []*registration
	nested bool // included in or mounted on another one
}

// registration is one statement that adds something to a router: a route, an
// included router, a mounted application or an exception handler.
type registration struct {
	method string // the method called: "get", "include_router", ...
	target string // the object it is called on
	call   expr
	node   syntax.Node // the decorator or the call statement
	fn     *def        // the decorated function
	scope  *scope
	loop   bool
}

// callSite is a call of a named function, to bind the parameters of
// registration helpers such as "setup(app)".
type callSite struct {
	call  expr
	scope *scope
}

// collection is what one pass over the files finds.
type collection struct {
	routers []*router
	byKey   map[key]*router
	fields  map[string]*router // "class file:class:self.x"
	regs    []*registration
	calls   map[string][]callSite // by last part of the called name
}

func (c *code) collectRouters() *collection {
	out := &collection{byKey: map[key]*router{}, fields: map[string]*router{}, calls: map[string][]callSite{}}
	for _, file := range c.files() {
		f, _ := c.ix.File(file)
		c.visit(out, f.Tree.Root(), c.module(file), nil, false)
	}
	return out
}

func (c *code) visit(out *collection, n syntax.Node, s *scope, class *def, loop bool) {
	switch n.Kind() {
	case "decorated_definition":
		definition := n.Field("definition")
		if definition.Kind() == "function_definition" {
			fn := &def{kind: defFunction, name: definition.Field("name").Text(),
				file: s.file, node: definition, scope: s, owner: class}
			for _, d := range namedChildren(n) {
				if d.Kind() == "decorator" {
					c.decorator(out, d, fn, s, loop)
				}
			}
		}
		c.visit(out, definition, s, class, loop)
		return
	case "function_definition":
		inner := s.child(n, class)
		for _, child := range namedChildren(n.Field("body")) {
			c.visit(out, child, inner, nil, false)
		}
		return
	case "class_definition":
		owner := &def{kind: defClass, name: n.Field("name").Text(), file: s.file, node: n, scope: s}
		for _, child := range namedChildren(n.Field("body")) {
			c.visit(out, child, s, owner, loop)
		}
		return
	case "for_statement", "while_statement":
		loop = true
	case "assignment":
		c.assignment(out, n, s)
	case "call":
		c.call(out, n, s, loop)
	}
	for _, child := range namedChildren(n) {
		c.visit(out, child, s, class, loop)
	}
}

func (c *code) assignment(out *collection, n syntax.Node, s *scope) {
	right := n.Field("right")
	if right.Kind() != "call" {
		return
	}
	call := convert(right)
	isApp, ok := c.constructs(s, call)
	if !ok {
		return
	}
	left := n.Field("left").Text()
	r := &router{isApp: isApp, name: left, at: n, file: s.file, scope: s, call: call}
	out.routers = append(out.routers, r)
	out.byKey[key{s.file, n.Range().StartByte}] = r
	if rest, self := strings.CutPrefix(left, "self."); self {
		if class := s.enclosingClass(); class != nil {
			out.fields[fieldKey(class, rest)] = r
		}
	}
}

func fieldKey(class *def, name string) string {
	return class.file + ":" + class.name + ":" + name
}

// constructs reports whether a call creates an application or a router,
// directly or through a subclass of the project.
func (c *code) constructs(s *scope, call expr) (isApp, ok bool) {
	if call.base == nil || call.base.kind != exprName {
		return false, false
	}
	d, found := c.denote(s, call.base.text)
	if !found {
		return false, false
	}
	name := libraryName(d, framework)
	if d.kind == defClass {
		name, _ = c.extends(d, []string{framework}, "FastAPI", "APIRouter")
	}
	return name == "FastAPI", name == "FastAPI" || name == "APIRouter"
}

func (c *code) decorator(out *collection, d syntax.Node, fn *def, s *scope, loop bool) {
	children := namedChildren(d)
	if len(children) == 0 {
		return
	}
	call := convert(children[0])
	if call.kind != exprCall || call.base.kind != exprName {
		return
	}
	dot := strings.LastIndex(call.base.text, ".")
	if dot < 0 {
		return
	}
	method := call.base.text[dot+1:]
	if _, verb := verbs[method]; !verb && method != "api_route" && method != "exception_handler" {
		return
	}
	out.regs = append(out.regs, &registration{
		method: method, target: call.base.text[:dot], call: call, node: d, fn: fn, scope: s, loop: loop,
	})
}

func (c *code) call(out *collection, n syntax.Node, s *scope, loop bool) {
	if n.Parent().Kind() == "decorator" {
		return
	}
	call := convert(n)
	if call.base == nil || call.base.kind != exprName {
		return
	}
	name := call.base.text
	out.calls[last(name)] = append(out.calls[last(name)], callSite{call, s})
	dot := strings.LastIndex(name, ".")
	if dot < 0 {
		return
	}
	switch method := name[dot+1:]; method {
	case "include_router", "add_api_route", "mount", "add_exception_handler":
		out.regs = append(out.regs, &registration{
			method: method, target: name[:dot], call: call, node: n, scope: s, loop: loop,
		})
	}
}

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
	walkBody(d.node.Field("body"), func(n syntax.Node) {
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
func walkBody(n syntax.Node, visit func(syntax.Node)) {
	for _, c := range namedChildren(n) {
		switch c.Kind() {
		case "function_definition", "class_definition", "decorated_definition":
			continue
		}
		visit(c)
		walkBody(c, visit)
	}
}
