package fastapi

import (
	"slices"
	"strings"
)

// callable returns the project function an expression names: a function, a
// static method or a method of an object whose class is known. Constructing a
// class and calling a library are not calls of the project.
func (c *code) callable(s *scope, e expr, depth int) *def {
	if depth > maxDepth {
		return nil
	}
	if e.kind == exprAttr { // a method of what a call returns
		if class := c.built(s, *e.base, depth+1); class != nil {
			if m, ok := c.member(class, e.text, 0); ok && m.kind == defFunction {
				return m
			}
		}
		return nil
	}
	if e.kind != exprName {
		return nil
	}
	if d, ok := c.denote(s, e.text); ok {
		if d.kind == defFunction {
			return d
		}
		if d.kind != defVariable || d.owner == nil {
			return nil
		}
	}
	dot := strings.LastIndex(e.text, ".")
	if dot < 0 {
		return nil
	}
	class := c.classOf(s, e.text[:dot], depth+1)
	if class == nil {
		return nil
	}
	if m, ok := c.member(class, e.text[dot+1:], 0); ok && m.kind == defFunction {
		return m
	}
	return nil
}

// classOf returns the project class of the object a name holds.
func (c *code) classOf(s *scope, name string, depth int) *def {
	if depth > maxDepth {
		return nil
	}
	if name == "self" || name == "cls" {
		return s.enclosingClass()
	}
	if dot := strings.LastIndex(name, "."); dot >= 0 {
		if owner := c.classOf(s, name[:dot], depth+1); owner != nil {
			return c.fieldClass(owner, name[dot+1:], depth+1)
		}
	}
	d, ok := c.denote(s, name)
	if !ok {
		return nil
	}
	switch d.kind {
	case defClass:
		return d
	case defVariable:
		if class := c.annotated(d.scope, d.node.Field("type"), depth+1); class != nil {
			if built := c.built(d.scope, d.value(), depth+1); built != nil {
				return built
			}
			return class
		}
		return c.built(d.scope, d.value(), depth+1)
	case defParam:
		for _, p := range parameters(d.scope.fn) {
			if p.name == d.name {
				return c.parameterClass(d.scope, p, depth+1)
			}
		}
	}
	return nil
}

// annotated returns the class an annotation names.
func (c *code) annotated(s *scope, n nodeT, depth int) *def {
	if n.IsZero() {
		return nil
	}
	return c.typeOf(s, convert(n), nil, depth).plain
}

// parameterClass prefers what the provider of a dependency builds to the
// annotated type.
func (c *code) parameterClass(s *scope, p parameter, depth int) *def {
	var t typeInfo
	if !p.annotation.zero() {
		t = c.typeOf(s, p.annotation, nil, 0)
	}
	calls := []metadata{{p.value, s}}
	for _, m := range append(calls, t.meta...) {
		if m.e.zero() || !c.isDepends(m.s, m.e) {
			continue
		}
		target, ok := m.e.argAt(0, "dependency")
		if !ok {
			break
		}
		if target.kind == exprName {
			if d, found := c.denote(m.s, target.text); found && d.kind == defFunction {
				if built := c.returned(d, depth+1); built != nil {
					return built
				}
			} else if found && d.kind == defClass {
				return d
			}
		}
	}
	return t.plain
}

// built returns the class of the value of an expression.
func (c *code) built(s *scope, e expr, depth int) *def {
	if depth > maxDepth || e.zero() {
		return nil
	}
	if e.kind == exprName {
		return c.classOf(s, e.text, depth+1)
	}
	if e.kind != exprCall {
		return nil
	}
	if e.base.kind == exprSubscript && e.base.base.kind == exprName { // Generic[T](...)
		e.base = e.base.base
	}
	if e.base.kind == exprName {
		if d, ok := c.denote(s, e.base.text); ok && d.kind == defClass {
			return d
		}
	}
	if fn := c.callable(s, *e.base, depth+1); fn != nil {
		return c.returned(fn, depth+1)
	}
	return nil
}

// returned returns the class a function builds in every return, else the class
// of its annotation.
func (c *code) returned(fn *def, depth int) *def {
	if depth > maxDepth {
		return nil
	}
	s := fn.scope.child(fn.node, fn.owner)
	var classes []*def
	same := true
	walkBody(fn.node.Field("body"), func(n nodeT) {
		if n.Kind() != "return_statement" && n.Kind() != "yield" {
			return
		}
		for _, v := range namedChildren(n) {
			class := c.built(s, convert(v), depth+1)
			if class == nil || len(classes) > 0 && classes[0].key() != class.key() {
				same = false
				continue
			}
			classes = append(classes, class)
		}
	})
	if same && len(classes) > 0 {
		return classes[0]
	}
	t := c.annotated(fn.scope, fn.node.Field("return_type"), depth+1)
	return t
}

// fieldClass returns the class of "self.name", from the class body or from what
// __init__ assigns.
func (c *code) fieldClass(owner *def, name string, depth int) *def {
	if f, ok := c.member(owner, name, 0); ok && f.kind == defVariable {
		if class := c.annotated(f.scope, f.node.Field("type"), depth); class != nil {
			return class
		}
		return c.built(f.scope, f.value(), depth)
	}
	if f, ok := c.member(owner, name, 0); ok && f.kind == defFunction && strings.Contains(f.node.Parent().Text(), "property") {
		return c.returned(f, depth+1)
	}
	init, ok := c.member(owner, "__init__", 0)
	if !ok || init.kind != defFunction {
		return nil
	}
	s := init.scope.child(init.node, init.owner)
	var out *def
	walkBody(init.node.Field("body"), func(n nodeT) {
		if out != nil || n.Kind() != "assignment" || n.Field("left").Text() != "self."+name {
			return
		}
		if out = c.annotated(s, n.Field("type"), depth); out == nil {
			out = c.built(s, convert(n.Field("right")), depth)
		}
	})
	return out
}

// implementations returns the concrete methods behind a method of an abstract
// class or protocol, or nil when the method is concrete itself.
func (c *code) implementations(method *def) (found []*def, abstract bool) {
	class := method.owner
	if class == nil {
		return nil, false
	}
	body := method.node.Field("body").Text()
	_, protocol := c.extends(class, []string{"typing", "typing_extensions"}, "Protocol")
	stub := body == "..." || body == "pass" || strings.Contains(body, "NotImplementedError")
	decorated := strings.Contains(method.node.Parent().Text(), "@abstractmethod")
	if !decorated && ((!protocol && !stub) || !c.abstractClass(class)) {
		return nil, false
	}
	f, ok := c.ix.File(class.file)
	if !ok {
		return nil, true
	}
	qualified := class.name
	if f.Package != "" {
		qualified = f.Package + "." + class.name
	}
	for _, sym := range c.ix.Implementations(qualified) {
		if isTestFile(sym.File) {
			continue
		}
		if m, ok := c.member(c.fromSymbol(sym), method.name, 0); ok && m.kind == defFunction && m.key() != method.key() {
			found = append(found, m)
		}
	}
	slices.SortFunc(found, func(a, b *def) int { return strings.Compare(a.symbol(), b.symbol()) })
	return found, true
}

func (c *code) abstractClass(class *def) bool {
	if _, ok := c.extends(class, []string{"abc", "typing", "typing_extensions"}, "ABC", "Protocol"); ok {
		return true
	}
	return strings.Contains(class.node.Field("body").Text(), "NotImplementedError")
}
