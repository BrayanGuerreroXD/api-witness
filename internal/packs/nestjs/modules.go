package nestjs

import (
	"slices"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
)

// provider is what a token of the module graph stands for.
type provider struct {
	class  *class // nil when a value or a factory provides it
	opaque bool
	choice bool // depends on a condition
	ref    knowledge.SourceRef
}

// graph is what the modules of one application register.
type graph struct {
	controllers []*class
	providers   map[string]provider // by token
	prefixes    map[*class]string   // RouterModule prefix of a module
	moduleOf    map[*class]*class   // controller to its module
	dynamic     map[*class][]dynamicModule
	visited     map[*class]bool
	chosen      []choiceOf
	open        bool // some registrations cannot be read
	// pipes and the like registered through APP_ tokens
	pipes, filters, guards, interceptors []component
}

type dynamicModule struct {
	symbol string
	source knowledge.SourceRef
}

// loadGraph walks the modules from the root module of the application.
func (a *analysis) loadGraph() {
	g := &graph{
		providers: map[string]provider{}, prefixes: map[*class]string{}, moduleOf: map[*class]*class{},
		dynamic: map[*class][]dynamicModule{}, visited: map[*class]bool{},
	}
	a.graph = g
	if a.app.root == nil {
		a.gap(knowledge.GapDynamicDispatch, "NestFactory.create",
			"The root module cannot be read, so no route of this application is listed.", "", a.app.source)
		return
	}
	a.module(a.app.root, 0)
}

func (a *analysis) module(m *class, depth int) {
	g := a.graph
	if g.visited[m] || depth > 4*maxDepth {
		return
	}
	g.visited[m] = true
	d, ok := m.decorators.find("Module")
	if !ok {
		return
	}
	a.registrations(m, m.file, unwrap(d.arg(0)), depth)
}

// registrations reads the object of @Module or of a dynamic module.
func (a *analysis) registrations(m *class, file string, object syntax.Node, depth int) {
	g := a.graph
	for _, key := range []string{"imports", "controllers", "providers"} {
		n, open := property(object, key)
		g.open = g.open || open
		if n.IsZero() {
			continue
		}
		a.elements(file, n, depth, func(at string, e syntax.Node) { a.register(m, at, key, e, depth) })
	}
}

// register reads one entry of the lists of a module.
func (a *analysis) register(m *class, file, key string, e syntax.Node, depth int) {
	g := a.graph
	if depth > 4*maxDepth {
		return
	}
	if sides := branches(e); sides != nil {
		a.conditional(m, file, key, e, sides, depth)
		return
	}
	if e.Kind() == "identifier" && a.resolve(file, e.Text()) == nil {
		if at, v, ok := a.constant(file, e.Text()); ok && (branches(v) != nil || key != "providers") {
			a.register(m, at, key, unwrap(v), depth+1)
			return
		}
	}
	switch key {
	case "imports":
		a.imported(file, e, depth)
	case "controllers":
		if c := a.resolve(file, e.Text()); c != nil {
			if !slices.Contains(g.controllers, c) {
				g.controllers = append(g.controllers, c)
				g.moduleOf[c] = m
			}
		} else {
			g.open = true
		}
	case "providers":
		a.provide(file, e)
	}
}

// elements visits the entries of a list, through constants and spreads.
func (a *analysis) elements(file string, n syntax.Node, depth int, fn func(string, syntax.Node)) {
	n = unwrap(n)
	if depth > 4*maxDepth {
		return
	}
	switch n.Kind() {
	case "ternary_expression", "binary_expression":
		fn(file, n)
	case "array":
		for _, c := range n.NamedChildren() {
			if c.Kind() == "comment" {
				continue
			}
			if c.Kind() == "spread_element" {
				a.elements(file, c.NamedChildren()[0], depth+1, fn)
				continue
			}
			fn(file, unwrap(c))
		}
	case "identifier", "shorthand_property_identifier":
		if at, v, ok := a.constant(file, n.Text()); ok {
			a.elements(at, v, depth+1, fn)
			return
		}
		a.graph.open = true
	default:
		a.graph.open = true
	}
}

// imported follows one entry of "imports".
func (a *analysis) imported(file string, e syntax.Node, depth int) {
	g := a.graph
	switch e.Kind() {
	case "identifier":
		if c := a.resolve(file, e.Text()); c != nil {
			a.module(c, depth+1)
		} else if module, _ := a.origin(file, e.Text()); module == "" {
			g.open = true
		}
	case "call_expression":
		fn := callee(e)
		if fn.Text() == "forwardRef" {
			visit(e.Field("arguments"), func(n syntax.Node) bool {
				if n.Kind() == "identifier" {
					if c := a.resolve(file, n.Text()); c != nil {
						a.module(c, depth+1)
					}
				}
				return true
			})
			return
		}
		object := fn.Field("object")
		if module, name := a.origin(file, object.Text()); module == "@nestjs/core" && name == "RouterModule" {
			a.routerPrefixes(file, arguments(e), "", depth)
			return
		}
		if c := a.resolve(file, object.Text()); c != nil {
			a.dynamic(c, fn.Field("property").Text(), depth)
		}
	default:
		g.open = true
	}
}

// dynamic reads a module built by a static method. What it registers may
// depend on its arguments, so it always leaves a gap.
func (a *analysis) dynamic(m *class, name string, depth int) {
	g := a.graph
	method, ok := a.method(m, name)
	symbol := m.name + "." + name
	source := a.ref(m.file, m.node.Field("name"), m.name)
	var object syntax.Node
	if ok {
		source = a.ref(method.owner.file, method.node.Field("name"), symbol)
		visit(method.node.Field("body"), func(n syntax.Node) bool {
			if n.Kind() == "return_statement" && len(n.NamedChildren()) > 0 {
				if v := unwrap(n.NamedChildren()[0]); v.Kind() == "object" && object.IsZero() {
					object = v
				}
			}
			return true
		})
	}
	g.dynamic[m] = append(g.dynamic[m], dynamicModule{symbol: symbol, source: source})
	a.gap(knowledge.GapDynamicDispatch, symbol,
		"A dynamic module decides what it registers when the application starts.", "", source)
	a.module(m, depth+1)
	if !object.IsZero() {
		a.registrations(m, method.owner.file, object, depth+1)
	}
}

// routerPrefixes reads RouterModule.register([{path, module, children}]).
func (a *analysis) routerPrefixes(file string, args []syntax.Node, base string, depth int) {
	if len(args) == 0 {
		return
	}
	a.elements(file, args[0], depth, func(at string, e syntax.Node) {
		if e.Kind() == "identifier" {
			if c := a.resolve(at, e.Text()); c != nil {
				a.graph.prefixes[c] = base
			}
			return
		}
		p, _ := property(e, "path")
		v := a.text(at, p, nil, 0)
		m, _ := property(e, "module")
		c := a.resolve(at, m.Text())
		if !v.known {
			a.app.unreadable = true
			a.app.settingGaps = append(a.app.settingGaps, settingGap(symbolOf(v, p),
				"A RouterModule path cannot be read, so routes are not listed.", a.ref(at, e, "RouterModule")))
			return
		}
		full := base + "/" + v.text
		if c != nil {
			a.graph.prefixes[c] = full
		}
		if children, _ := property(e, "children"); !children.IsZero() && depth < maxDepth {
			a.routerPrefixes(at, []syntax.Node{children}, full, depth+1)
		}
	})
}
