package nestjs

import (
	"path"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// component is a pipe, filter or guard applied somewhere.
type component struct {
	name, module string
	class        *class // nil for a library one
	options      syntax.Node
	file         string // of the options
	opaque       bool   // what it is cannot be read
	ref          knowledge.SourceRef
}

// application is one program that serves HTTP.
type application struct {
	dir, file string
	root      *class
	source    knowledge.SourceRef // where it is created
	listens   bool

	prefix      string
	prefixRef   knowledge.SourceRef
	excluded    []exclusion
	versioned   bool // by URI
	byHeader    bool
	vPrefix     string
	vDefault    []string
	unreadable  bool // the prefix or versioning is unknown: no route is listed
	settingGaps []knowledge.Gap

	pipes, filters, guards, interceptors []component
}

type exclusion struct{ method, path string }

// applications finds the programs, in order of folder.
func (a *analysis) applications() []*application {
	var found []*application
	for _, file := range a.idx.Files() {
		f, ok := a.idx.File(file)
		if !ok || f.Tree == nil || f.Language != syntax.TypeScript || isTestFile(file) {
			continue
		}
		visit(f.Tree.Root(), func(n syntax.Node) bool {
			if n.Kind() != "call_expression" {
				return true
			}
			fn := callee(n)
			module, name := a.origin(file, fn.Field("object").Text())
			if module != "@nestjs/core" || name != "NestFactory" || fn.Field("property").Text() != "create" {
				return true
			}
			found = append(found, a.bootstrap(file, n))
			return false
		})
	}
	slices.SortStableFunc(found, func(x, y *application) int {
		if c := strings.Compare(x.dir, y.dir); c != 0 {
			return c
		}
		if main := path.Base(x.file) == "main.ts"; main != (path.Base(y.file) == "main.ts") {
			if main {
				return -1
			}
			return 1
		}
		return 0
	})
	// A program that loads a module without listening, such as one that writes
	// the API description, serves nothing.
	serving := slices.Clone(found)
	found = slices.DeleteFunc(found, func(x *application) bool {
		return !x.listens && slices.ContainsFunc(serving, func(y *application) bool { return y.listens && y.root == x.root })
	})
	// Another entry point of the same program adds nothing.
	found = slices.CompactFunc(found, func(x, y *application) bool {
		return x.dir == y.dir && x.root == y.root && x.prefix == y.prefix && x.versioned == y.versioned
	})
	a.apps = found
	return found
}

func appDir(file string) string {
	dir := path.Dir(file)
	if before, _, ok := strings.Cut("/"+dir+"/", "/src/"); ok {
		dir = strings.Trim(before, "/")
	}
	if dir == "." {
		return ""
	}
	return dir
}

// bootstrap reads one call of NestFactory.create and the settings applied to
// the application it returns.
func (a *analysis) bootstrap(file string, create syntax.Node) *application {
	app := &application{dir: appDir(file), file: file, vPrefix: "v", source: a.ref(file, create, "bootstrap")}
	if args := arguments(create); len(args) > 0 {
		root := args[0]
		if root.Kind() == "call_expression" {
			root = root.Field("function").Field("object")
		}
		app.root = a.resolve(file, root.Text())
	}
	variable, body := "", syntax.Node{}
	for p := create.Parent(); !p.IsZero(); p = p.Parent() {
		if p.Kind() == "variable_declarator" && variable == "" {
			variable = p.Field("name").Text()
		}
		if p.Kind() == "statement_block" {
			body = p
			break
		}
	}
	if variable != "" {
		a.configure(app, file, body, variable, 0)
	}
	return app
}

// configure reads the calls made on the application variable, and follows the
// project functions that receive it.
func (a *analysis) configure(app *application, file string, body syntax.Node, variable string, depth int) {
	if depth > maxDepth {
		return
	}
	locals := localsOf(body)
	visit(body, func(n syntax.Node) bool {
		if n.Kind() != "call_expression" {
			return true
		}
		fn, args := callee(n), arguments(n)
		if fn.Kind() == "identifier" {
			at := slices.IndexFunc(args, func(x syntax.Node) bool { return x.Text() == variable })
			if s, ok := a.idx.Resolve(file, fn.Text()); ok && at >= 0 && s.Kind == reader.KindFunction {
				params := s.Node.Field("parameters")
				functionBody := s.Node.Field("body")
				if v := s.Node.Field("value"); !v.IsZero() {
					params, functionBody = v.Field("parameters"), v.Field("body")
				}
				if p := params.NamedChildren(); at < len(p) {
					a.configure(app, s.File, functionBody, p[at].Field("pattern").Text(), depth+1)
				}
			}
			return true
		}
		if fn.Field("object").Text() != variable {
			return true
		}
		ref := a.ref(file, n, "bootstrap")
		switch fn.Field("property").Text() {
		case "listen":
			app.listens = true
		case "setGlobalPrefix":
			a.globalPrefix(app, file, args, locals, ref)
		case "enableVersioning":
			a.versioning(app, file, args, locals, ref)
		case "useGlobalPipes":
			app.pipes = append(app.pipes, a.components(file, args, locals, ref)...)
		case "useGlobalFilters":
			app.filters = append(app.filters, a.components(file, args, locals, ref)...)
		case "useGlobalGuards":
			app.guards = append(app.guards, a.components(file, args, locals, ref)...)
		case "useGlobalInterceptors":
			app.interceptors = append(app.interceptors, a.components(file, args, locals, ref)...)
		}
		return true
	})
}

// localsOf returns the variables a block declares with a value. One that is
// assigned again has no known value.
func localsOf(body syntax.Node) map[string]syntax.Node {
	out := map[string]syntax.Node{}
	visit(body, func(n syntax.Node) bool {
		if n.Kind() == "variable_declarator" && n.Field("name").Kind() == "identifier" {
			out[n.Field("name").Text()] = n.Field("value")
		}
		return true
	})
	visit(body, func(n syntax.Node) bool {
		if n.Kind() == "assignment_expression" || n.Kind() == "augmented_assignment_expression" {
			if name := n.Field("left").Text(); !out[name].IsZero() {
				out[name] = syntax.Node{}
			}
		}
		return true
	})
	return out
}

// components reads pipes, filters, guards and interceptors given as classes,
// instances or factory calls.
func (a *analysis) components(file string, args []syntax.Node, locals map[string]syntax.Node, ref knowledge.SourceRef) []component {
	var out []component
	for _, n := range args {
		out = append(out, a.component(file, n, locals, ref, 0))
	}
	return out
}

func (a *analysis) component(file string, n syntax.Node, locals map[string]syntax.Node, ref knowledge.SourceRef, depth int) component {
	n = unwrap(n)
	c := component{file: file, ref: ref}
	name := n
	var args []syntax.Node
	switch n.Kind() {
	case "new_expression":
		name, args = n.Field("constructor"), arguments(n)
	case "call_expression":
		name, args = n.Field("function"), arguments(n)
	case "identifier":
		if v, ok := locals[n.Text()]; ok && depth < maxDepth {
			return a.component(file, v, locals, ref, depth+1)
		}
	case "spread_element":
		c.opaque = true
	}
	c.module, c.name = a.origin(file, name.Text())
	if c.module == "" {
		c.class = a.resolve(file, name.Text())
		c.opaque = c.opaque || c.class == nil
	}
	if n.Kind() == "call_expression" && len(args) > 0 {
		if v := a.text(file, args[0], locals, 0); v.known {
			c.name += "(" + v.text + ")"
		}
	}
	if len(args) > 0 && n.Kind() == "new_expression" {
		c.options = unwrap(args[0])
		if v, ok := locals[c.options.Text()]; ok {
			c.options = unwrap(v)
		} else if at, v, ok := a.constant(file, c.options.Text()); ok {
			c.options, c.file = unwrap(v), at
		}
	}
	return c
}
