package nestjs

import (
	"regexp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

var routeMethods = map[string][]string{
	"Get": {"GET"}, "Post": {"POST"}, "Put": {"PUT"}, "Delete": {"DELETE"}, "Patch": {"PATCH"},
	"Options": {"OPTIONS"}, "Head": {"HEAD"}, "Sse": {"GET"},
	"All": {"GET", "POST", "PUT", "PATCH", "DELETE"},
}

// controllerInfo is what @Controller and the other class decorators state.
type controllerInfo struct {
	class      *class
	decorators decorators // of the class and of its parents
	paths      []string
	versions   []string // nil when none is stated
	source     knowledge.SourceRef
}

// route is one handler under one method and path.
type route struct {
	controller *controllerInfo
	method     member
	decorators decorators // of the handler
	verb       string     // the route decorator name
	mapping    knowledge.SourceRef
}

func (a *analysis) controller(c *class) {
	lineage := a.lineage(c)
	info := &controllerInfo{class: c, source: a.ref(c.file, c.node.Field("name"), c.name)}
	for _, t := range lineage {
		info.decorators = append(info.decorators, a.expand(t.file, t.decorators, c.name)...)
	}
	d, ok := info.decorators.find("Controller")
	if !ok {
		return
	}
	info.source = a.ref(c.file, d.node, c.name)
	if x, ok := foreign(info.decorators, "Crud"); ok {
		a.unsupported(c.name, "@Crud from "+x.module+" generates routes that are not read.", "", a.ref(c.file, x.node, c.name))
	}
	if top := lineage[len(lineage)-1]; !top.super().IsZero() && a.parent(top) == nil {
		a.unsupported(c.name, "Routes inherited from a library class are not read.", "", a.ref(top.file, top.super(), top.name))
	}
	if !a.controllerOptions(info, d) {
		return
	}
	seen := map[string]bool{}
	for _, t := range lineage {
		for _, m := range a.members(t, "method_definition") {
			if seen[m.name] {
				continue
			}
			seen[m.name] = true
			a.handler(info, m)
		}
	}
}

func foreign(d decorators, name string) (decorator, bool) {
	i := slices.IndexFunc(d, func(x decorator) bool { return x.module != "" && x.name == name })
	if i < 0 {
		return decorator{}, false
	}
	return d[i], true
}

// controllerOptions reads the path and version of @Controller.
func (a *analysis) controllerOptions(info *controllerInfo, d decorator) bool {
	file, arg := info.class.file, unwrap(d.arg(0))
	pathNode := arg
	if arg.Kind() == "object" {
		pathNode, _ = property(arg, "path")
		if v, _ := property(arg, "version"); !v.IsZero() && a.app.versioned {
			versions, ok, symbol := a.versions(file, v, nil)
			if !ok {
				a.gap(knowledge.GapDynamicRoute, symbol, "The version is set at run time, so these routes are not listed.",
					"", info.source)
				return false
			}
			info.versions = versions
		}
	}
	paths, ok := a.paths(file, pathNode, info.source)
	info.paths = paths
	return ok
}

// paths reads one path or a list of them.
func (a *analysis) paths(file string, n syntax.Node, source knowledge.SourceRef) ([]string, bool) {
	n = unwrap(n)
	if n.IsZero() {
		return []string{""}, true
	}
	list := []syntax.Node{n}
	if n.Kind() == "array" {
		list = n.NamedChildren()
	}
	var out []string
	for _, c := range list {
		v := a.text(file, c, nil, 0)
		if !v.known {
			a.gap(knowledge.GapDynamicRoute, symbolOf(v, c), "A path is set at run time, so its routes are not listed.", "", source)
			continue
		}
		if v.setting != "" {
			a.gap(knowledge.GapDynamicRoute, v.setting,
				"A path comes from a setting; its default is used and the environment can change it.", "", source)
		}
		out = append(out, v.text)
	}
	return out, len(out) > 0
}

// expand adds what a decorator built by applyDecorators stands for.
func (a *analysis) expand(file string, in decorators, symbol string) decorators {
	out := slices.Clone(in)
	for _, d := range in {
		if d.module != "" {
			continue
		}
		at, body, ok := a.function(file, d.name)
		if !ok {
			continue
		}
		visit(body, func(n syntax.Node) bool {
			if n.Kind() != "call_expression" {
				return true
			}
			if _, name := a.origin(at, n.Field("function").Text()); name != "applyDecorators" {
				return true
			}
			for _, arg := range arguments(n) {
				fn := arg.Field("function")
				module, name := a.origin(at, fn.Text())
				switch {
				case !strings.HasPrefix(module, "@nestjs/"):
				case name == "UseGuards":
					out = append(out, decorator{name: name, module: module, args: arguments(arg), node: d.node})
				case slices.Contains([]string{"HttpCode", "UsePipes", "UseFilters", "Version", "Redirect", "UseInterceptors"}, name) ||
					routeMethods[name] != nil:
					a.unsupported(symbol, "@"+d.name+" applies @"+name+", which is not read through a composed decorator.", "",
						a.ref(file, d.node, symbol))
				}
			}
			return false
		})
	}
	return out
}

// function returns the body of a project function.
func (a *analysis) function(file, name string) (string, syntax.Node, bool) {
	s, ok := a.idx.Resolve(file, name)
	if !ok {
		return "", syntax.Node{}, false
	}
	n := s.Node
	if v := n.Field("value"); !v.IsZero() {
		n = v
	}
	body := n.Field("body")
	return s.File, body, !body.IsZero() && n.Kind() != "class_declaration"
}

// handler lists the operations of one method.
func (a *analysis) handler(info *controllerInfo, m member) {
	decs := a.expand(m.owner.file, m.decorators, m.symbol())
	i := slices.IndexFunc(decs, func(d decorator) bool {
		return d.module == "@nestjs/common" && routeMethods[d.name] != nil
	})
	if i < 0 {
		return
	}
	d, symbol := decs[i], info.class.name+"."+m.name
	r := route{controller: info, method: m, decorators: decs, verb: d.name,
		mapping: a.ref(m.owner.file, d.node, symbol)}
	paths, ok := a.paths(m.owner.file, d.arg(0), r.mapping)
	if !ok {
		return
	}
	versions, ok := a.routeVersions(r)
	if !ok {
		return
	}
	for _, base := range info.paths {
		for _, sub := range paths {
			for _, version := range versions {
				for _, verb := range routeMethods[d.name] {
					a.operation(r, verb, base, sub, version)
				}
			}
		}
	}
}

func (a *analysis) routeVersions(r route) ([]string, bool) {
	if !a.app.versioned {
		return []string{neutralVersion}, true
	}
	if d, ok := r.decorators.find("Version"); ok {
		versions, ok, symbol := a.versions(r.method.owner.file, d.arg(0), nil)
		if !ok {
			a.gap(knowledge.GapDynamicRoute, symbol, "The version is set at run time, so this route is not listed.", "",
				a.ref(r.method.owner.file, d.node, r.method.symbol()))
		}
		return versions, ok
	}
	if r.controller.versions != nil {
		return r.controller.versions, true
	}
	if a.app.vDefault != nil {
		return a.app.vDefault, true
	}
	return []string{neutralVersion}, true
}

// segments splits paths into their parts.
func segments(paths ...string) []string {
	var out []string
	for _, p := range paths {
		for s := range strings.SplitSeq(p, "/") {
			if s != "" {
				out = append(out, s)
			}
		}
	}
	return out
}

var optionalRest = regexp.MustCompile(`\{/\*[^}]*\}|/?\(\.\*\)`)

func excluded(list []exclusion, verb string, route []string) bool {
	return slices.ContainsFunc(list, func(e exclusion) bool {
		if e.method != "" && e.method != "ALL" && e.method != verb {
			return false
		}
		// "{/*name}" and "(.*)" stand for whatever follows, or nothing.
		want := segments(optionalRest.ReplaceAllString(e.path, "/*"))
		for i, w := range want {
			if strings.Contains(w, "*") {
				return len(route) >= i
			}
			if i >= len(route) || w != route[i] && !strings.HasPrefix(w, ":") {
				return false
			}
		}
		return len(want) == len(route)
	})
}

// operation lists one method and path and reads what the handler does.
func (a *analysis) operation(r route, verb, base, sub, version string) {
	if a.app.unreadable {
		return
	}
	c := r.controller.class
	symbol := c.name + "." + r.method.name
	local := segments(a.graph.prefixes[a.graph.moduleOf[c]], base, sub)
	var parts []string
	var links []knowledge.SourceRef
	if a.app.prefix != "" && !excluded(a.app.excluded, verb, local) {
		parts = segments(a.app.prefix)
		links = append(links, a.app.prefixRef)
	}
	if version != neutralVersion {
		parts = append(parts, a.app.vPrefix+version)
	}
	parts = append(parts, local...)
	for i, p := range parts {
		name, isParam := strings.CutPrefix(p, ":")
		if strings.ContainsAny(name, "*+?(){}:") {
			a.unsupported(symbol, "The route pattern "+p+" is not read.", "", r.mapping)
			return
		}
		if isParam {
			parts[i] = "{" + name + "}"
		}
	}
	full := "/" + strings.Join(parts, "/")
	id := knowledge.OperationID(verb, full)
	if !a.claim(id) {
		return
	}
	if a.seen["operation "+id] {
		a.unsupported(symbol, "Another route of this application has the same method and path; the first one is described.",
			id, r.mapping)
		return
	}
	a.seen["operation "+id] = true
	links = append(links, r.controller.source)
	a.fact(knowledge.KindOperation, id, "", knowledge.Value{Method: verb, Path: full}, sourceEvidence(r.mapping, links...))
	for _, g := range a.app.settingGaps {
		a.gap(g.Reason, g.Symbol, g.Message, id, g.Source)
	}
	for _, d := range a.graph.dynamic[a.graph.moduleOf[c]] {
		a.gap(knowledge.GapDynamicDispatch, d.symbol, "", id, d.source)
	}
	a.describe(r, id, full)
}
