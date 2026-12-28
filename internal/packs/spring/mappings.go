package spring

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

var mappingVerbs = map[string]string{
	"GetMapping": "GET", "PostMapping": "POST", "PutMapping": "PUT", "DeleteMapping": "DELETE", "PatchMapping": "PATCH",
}

var mappingNames = []string{"GetMapping", "PostMapping", "PutMapping", "DeleteMapping", "PatchMapping", "RequestMapping"}

var controllerNames = []string{"RestController", "Controller"}

func (a *analysis) mapped(m *method) bool { return m.anns.has(mappingNames...) }

// endpoint is one handler method of a controller. declared holds the mapping,
// which may sit on an overridden method of a supertype.
type endpoint struct {
	controller *class
	method     *method
	declared   *method
}

// controller reads the handlers of one controller class.
func (a *analysis) controller(c *class) {
	if c.abstract || c.kind != "class" && c.kind != "record" || !a.stereotyped(c, controllerNames...) {
		return
	}
	a.libraryMappings(c)
	lineage := a.lineage(c)
	done := map[string]bool{}
	for _, t := range lineage {
		for _, m := range t.methods {
			key := signature(m)
			if m.ret.IsZero() || done[key] {
				continue
			}
			declared := a.declaring(lineage, m)
			if declared == nil {
				for _, an := range m.anns {
					if meta := a.resolve(t.file, an.full); meta != nil && meta.anns.has(mappingNames...) {
						a.unsupported(m.symbol(), "A composed mapping annotation of the project is not read.", "",
							a.ref(t.file, an.node, m.symbol()))
					}
				}
				continue
			}
			done[key] = true
			a.endpoint(endpoint{controller: c, method: m, declared: declared}, lineage)
		}
	}
}

func signature(m *method) string {
	parts := []string{m.name}
	for _, p := range m.params {
		parts = append(parts, simpleName(p.typ.Text()))
	}
	return strings.Join(parts, ",")
}

// declaring finds the method that carries the mapping of a handler.
func (a *analysis) declaring(lineage []*class, m *method) *method {
	if a.mapped(m) {
		return m
	}
	for _, t := range lineage {
		for _, other := range t.methods {
			if other.name == m.name && len(other.params) == len(m.params) && a.mapped(other) {
				return other
			}
		}
	}
	return nil
}

type prefix struct {
	path  string
	parts []knowledge.SourceRef
}

// paths evaluates the path arguments of a mapping annotation.
func (a *analysis) paths(c *class, an annotation, symbol string) ([]prefix, bool) {
	value, ok := an.arg("value", "path")
	if !ok {
		return []prefix{{}}, true
	}
	var out []prefix
	for _, n := range elements(value) {
		text, refs, ok := a.text(c, n, 0)
		if !ok || strings.Contains(text, "${") {
			a.gap(knowledge.GapDynamicRoute, symbol, "A mapping path is not a constant of the project.", "",
				a.ref(c.file, an.node, symbol))
			return nil, false
		}
		out = append(out, prefix{text, refs})
	}
	if len(out) == 0 {
		out = []prefix{{}}
	}
	return out, true
}

// classPrefixes returns the paths of the nearest class-level mapping.
func (a *analysis) classPrefixes(lineage []*class) ([]prefix, bool) {
	for _, t := range lineage {
		an, ok := t.anns.find("RequestMapping")
		if !ok {
			continue
		}
		found, ok := a.paths(t, an, t.short)
		for i := range found {
			found[i].parts = append(found[i].parts, a.ref(t.file, an.node, t.short))
		}
		return found, ok
	}
	return []prefix{{}}, true
}

// verbs returns the methods a mapping annotation accepts.
func verbs(an annotation) []string {
	if v, ok := mappingVerbs[an.name]; ok {
		return []string{v}
	}
	value, ok := an.arg("method")
	if !ok {
		return nil
	}
	var out []string
	for _, n := range elements(value) {
		if v := simpleName(n.Text()); !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

var pathVariableRegexp = regexp.MustCompile(`\{\*?([^{}/:]+)(?::(?:[^{}]|\{[^{}]*\})*)?\}`)

func joinPaths(parts ...string) string {
	out := ""
	for _, p := range parts {
		if p = strings.TrimPrefix(p, "/"); p != "" {
			out = strings.TrimSuffix(out, "/") + "/" + p
		}
	}
	if out == "" {
		return "/"
	}
	return out
}

// nameWildcards turns each segment that is one "*" into a path parameter, so
// that the route can be called, and returns the names given.
func nameWildcards(full string) (string, []string) {
	segments := strings.Split(full, "/")
	var names []string
	for i, segment := range segments {
		if segment != "*" {
			continue
		}
		name := "any"
		if len(names) > 0 {
			name += strconv.Itoa(len(names) + 1)
		}
		names, segments[i] = append(names, name), "{"+name+"}"
	}
	return strings.Join(segments, "/"), names
}

// endpoint emits the operations of one handler and everything about each.
func (a *analysis) endpoint(e endpoint, lineage []*class) {
	m := e.declared
	symbol := m.symbol()
	an, _ := m.anns.find(mappingNames...)
	methods := verbs(an)
	if len(methods) == 0 {
		a.unsupported(symbol, "A mapping without an HTTP method accepts any; none is assumed.", "",
			a.ref(m.owner.file, an.node, symbol))
		return
	}
	classPaths, ok := a.classPrefixes(lineage)
	methodPaths, ok2 := a.paths(m.owner, an, symbol)
	if !ok || !ok2 {
		return
	}
	mod := a.module(e.controller.file)
	basePath, baseSource, _ := a.settingsOf(e.controller.file)
	for _, cp := range classPaths {
		for _, mp := range methodPaths {
			full := pathVariableRegexp.ReplaceAllString(joinPaths(basePath, cp.path, mp.path), "{$1}")
			full, unnamed := nameWildcards(full)
			if strings.Contains(full, "*") {
				a.gap(knowledge.GapDynamicRoute, symbol, "A wildcard path matches several routes.", "",
					a.ref(m.owner.file, an.node, symbol))
				continue
			}
			parts := append(append([]knowledge.SourceRef{}, cp.parts...), mp.parts...)
			if basePath != "" {
				parts = append(parts, baseSource)
			}
			for _, verb := range methods {
				id := knowledge.OperationID(verb, full)
				if !a.claim(id, e.controller) {
					continue
				}
				mapping := a.ref(m.owner.file, an.node, symbol)
				a.fact(knowledge.KindOperation, id, "", knowledge.Value{Method: verb, Path: full},
					sourceEvidence(mapping, parts...))
				for _, name := range unnamed {
					required := true
					a.fact(knowledge.KindParameter, id, "path."+name,
						knowledge.Value{Location: "path", Name: name, Type: "string", Required: &required},
						sourceEvidence(mapping))
				}
				a.operation(e, id, mapping, mod)
			}
		}
	}
}
