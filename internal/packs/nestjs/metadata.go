package nestjs

import (
	"regexp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

var (
	publicMark = regexp.MustCompile(`(?i)public|skip|anonymous|noauth|allow`)
	publicArg  = regexp.MustCompile(`(?i)(public|skip|anonymous|optional)\w*\s*:\s*[^f\s]`)
	metadata   = regexp.MustCompile(`(?i)reflector|getAllAndOverride|getAllAndMerge|Reflect\.getMetadata`)
)

// meaning is what the presence of a metadata key makes a guard do.
type meaning int

const (
	unclear  meaning = iota
	enables          // without the key the request passes or fails outright
	disables         // with the key the request passes
)

// guardReads is what a guard of the project takes from route metadata.
type guardReads struct {
	reads bool
	keys  map[string]meaning
}

// enabled reports whether a guard reads metadata and, if so, whether a
// decorator of the route plainly makes it apply, and where.
func (a *analysis) enabled(r route, c component) (bool, knowledge.SourceRef, bool) {
	none := knowledge.SourceRef{}
	if c.class == nil {
		return false, none, false
	}
	g := a.readsOf(c.class)
	if !g.reads {
		return false, none, false
	}
	var at knowledge.SourceRef
	places := []struct {
		file, symbol string
		list         decorators
	}{
		{r.method.owner.file, r.method.symbol(), r.decorators},
		{r.controller.class.file, r.controller.class.name, r.controller.decorators},
	}
	for _, p := range places {
		for _, d := range p.list {
			keys := a.keysSet(p.file, d)
			public := d.module == "" && publicMark.MatchString(d.name) ||
				slices.ContainsFunc(d.args, func(n syntax.Node) bool { return publicArg.MatchString(n.Text()) })
			for _, key := range keys {
				m, read := g.keys[key]
				switch {
				case !read:
				case public || m == disables:
					return false, none, true
				case m == enables && at == none:
					at = a.ref(p.file, d.node, p.symbol)
				}
			}
		}
	}
	return at != none, at, true
}

// keysSet returns the metadata keys a decorator of a route sets.
func (a *analysis) keysSet(file string, d decorator) []string {
	if d.module == "@nestjs/common" && d.name == "SetMetadata" {
		return []string{a.token(file, d.arg(0))}
	}
	if d.module != "" {
		return nil
	}
	if _, v, ok := a.constant(file, d.name); ok && strings.Contains(v.Text(), "createDecorator") {
		return []string{d.name}
	}
	at, body, ok := a.function(file, d.name)
	if !ok {
		return nil
	}
	var out []string
	visit(body, func(n syntax.Node) bool {
		if n.Kind() == "call_expression" {
			if module, name := a.origin(at, callee(n).Text()); module == "@nestjs/common" && name == "SetMetadata" {
				if args := arguments(n); len(args) > 0 {
					out = append(out, a.token(at, args[0]))
				}
			}
		}
		return true
	})
	return out
}

// readsOf reads the methods of a guard.
func (a *analysis) readsOf(c *class) guardReads {
	if g, ok := a.guardMemo[c]; ok {
		return g
	}
	g := guardReads{keys: map[string]meaning{}}
	for _, t := range a.lineage(c) {
		g.reads = g.reads || metadata.MatchString(t.node.Text())
		for _, m := range a.members(t, "method_definition") {
			a.methodReads(t.file, m.node.Field("body"), g.keys)
		}
	}
	a.guardMemo[c] = g
	return g
}

// methodReads finds the keys a method reads, itself or through a function it
// calls, and what it does with each.
func (a *analysis) methodReads(file string, body syntax.Node, keys map[string]meaning) {
	visit(body, func(n syntax.Node) bool {
		if n.Kind() != "call_expression" {
			return true
		}
		var found []string
		if key, ok := a.reflected(file, n); ok {
			found = []string{key}
		} else if fn := callee(n); fn.Kind() == "identifier" {
			if at, inner, ok := a.function(file, fn.Text()); ok {
				visit(inner, func(x syntax.Node) bool {
					if x.Kind() == "call_expression" {
						if key, ok := a.reflected(at, x); ok {
							found = append(found, key)
						}
					}
					return true
				})
			}
		}
		if len(found) == 0 {
			return true
		}
		subject := n.Text()
		for p := n.Parent(); !p.IsZero(); p = p.Parent() {
			if p.Kind() == "variable_declarator" {
				subject = p.Field("name").Text()
				break
			}
			if p.Kind() != "await_expression" && p.Kind() != "parenthesized_expression" {
				break
			}
		}
		for _, key := range found {
			keys[key] = meaningOf(body, subject)
		}
		return true
	})
}

// reflected returns the key of a call that reads route metadata.
func (a *analysis) reflected(file string, n syntax.Node) (string, bool) {
	fn, args := callee(n), arguments(n)
	object, method := strings.ToLower(fn.Field("object").Text()), fn.Field("property").Text()
	read := strings.Contains(object, "reflector") &&
		(method == "get" || method == "getAllAndOverride" || method == "getAllAndMerge") ||
		object == "reflect" && method == "getMetadata"
	if !read || len(args) == 0 {
		return "", false
	}
	return a.token(file, args[0]), true
}

// meaningOf reads the conditions a method puts on a value taken from metadata.
func meaningOf(body syntax.Node, subject string) meaning {
	compact := func(s string) string { return strings.Join(strings.Fields(s), "") }
	name := compact(subject)
	absent := func(condition string) bool {
		rest, ok := strings.CutPrefix(condition, "!"+name)
		return ok && (rest == "" || strings.HasPrefix(rest, "||") || strings.HasPrefix(rest, "?.length") ||
			strings.HasPrefix(rest, ".length"))
	}
	out := unclear
	visit(body, func(n syntax.Node) bool {
		switch n.Kind() {
		case "if_statement":
			condition := compact(unwrap(n.Field("condition")).Text())
			then := compact(n.Field("consequence").Text())
			passes := strings.Contains(then, "returntrue")
			switch {
			case passes && (condition == name || condition == name+"===true" || strings.HasPrefix(condition, name+"&&")):
				out = disables
			case out != disables && absent(condition) && (passes || strings.Contains(then, "throw")):
				out = enables
			}
		case "return_statement":
			if values := n.NamedChildren(); len(values) > 0 && out != disables && absent(compact(unwrap(values[0]).Text())) {
				out = enables
			}
		}
		return true
	})
	return out
}
