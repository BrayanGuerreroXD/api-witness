package nestjs

import (
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// class is a class or interface of the project.
type class struct {
	name, file, qualified string
	node                  syntax.Node
	decorators            decorators
	abstract, iface       bool
}

// member is a method or field with its decorators.
type member struct {
	owner      *class
	name       string
	node       syntax.Node
	decorators decorators
}

func (m member) symbol() string { return m.owner.name + "." + m.name }

func classKey(file string, n syntax.Node) string {
	return file + "#" + strconv.Itoa(n.Range().StartByte)
}

// loadClasses reads the classes and interfaces outside test code.
func (a *analysis) loadClasses() {
	for _, file := range a.idx.Files() {
		f, ok := a.idx.File(file)
		if !ok || f.Tree == nil || f.Language != syntax.TypeScript || isTestFile(file) {
			continue
		}
		for _, s := range f.Symbols {
			if s.Kind != reader.KindClass && s.Kind != reader.KindInterface {
				continue
			}
			c := &class{
				name: s.Name, file: file, qualified: s.Qualified, node: s.Node,
				abstract: s.Abstract, iface: s.Kind == reader.KindInterface,
			}
			var decs []syntax.Node
			if p := s.Node.Parent(); p.Kind() == "export_statement" {
				decs = childrenOfKind(p, "decorator")
			}
			for _, d := range append(decs, childrenOfKind(s.Node, "decorator")...) {
				c.decorators = append(c.decorators, a.decorator(file, d))
			}
			a.classes[classKey(file, s.Node)] = c
			a.ordered = append(a.ordered, c)
			if !slices.Contains(a.names[c.name], file) {
				a.names[c.name] = append(a.names[c.name], file)
			}
		}
	}
}

// origin says where a name of a file comes from: a library and the name it
// exports, or the project.
func (a *analysis) origin(file, name string) (module, exported string) {
	f, ok := a.idx.File(file)
	if !ok {
		return "", name
	}
	head, rest, dotted := strings.Cut(name, ".")
	for _, imp := range f.Imports {
		if imp.Local != head || strings.HasPrefix(imp.Module, ".") {
			continue
		}
		if _, project := a.idx.Resolve(file, name); project {
			return "", name
		}
		exported = imp.Name
		if exported == "" || exported == "default" {
			exported = head
		}
		if dotted {
			exported += "." + rest
		}
		return libraryOf(imp.Module), exported
	}
	return "", name
}

// libraryOf reads "@nestjs/common/exceptions/http.exception" as
// "@nestjs/common".
func libraryOf(module string) string {
	parts := strings.Split(module, "/")
	if len(parts) > 2 && parts[0] == "@nestjs" {
		return parts[0] + "/" + parts[1]
	}
	return module
}

// resolve returns the class a name of a file refers to.
func (a *analysis) resolve(file, name string) *class {
	if i := strings.IndexByte(name, '<'); i >= 0 {
		name = name[:i]
	}
	key := file + "\x00" + strings.TrimSpace(name)
	if c, ok := a.classMemo[key]; ok {
		return c
	}
	var out *class
	s, ok := a.idx.Resolve(file, strings.TrimSpace(name))
	if ok && (s.Kind == reader.KindClass || s.Kind == reader.KindInterface) {
		out = a.classes[classKey(s.File, s.Node)]
	}
	a.classMemo[key] = out
	return out
}

// super returns the expression a class extends.
func (c *class) super() syntax.Node {
	return childOf(childOf(c.node, "class_heritage"), "extends_clause").Field("value")
}

// parent returns the project class a class extends.
func (a *analysis) parent(c *class) *class {
	if v := c.super(); v.Kind() == "identifier" || v.Kind() == "member_expression" {
		return a.resolve(c.file, v.Text())
	}
	return nil
}

// lineage returns a class and its project parents.
func (a *analysis) lineage(c *class) []*class {
	var out []*class
	for c != nil && len(out) < maxDepth && !slices.Contains(out, c) {
		out = append(out, c)
		c = a.parent(c)
	}
	return out
}

// members returns the methods or fields declared in a class.
func (a *analysis) members(c *class, kinds ...string) []member {
	key := classKey(c.file, c.node) + " " + strings.Join(kinds, ",")
	if out, ok := a.memberMemo[key]; ok {
		return out
	}
	var out []member
	var pending []syntax.Node
	body := c.node.Field("body")
	for _, n := range body.NamedChildren() {
		switch n.Kind() {
		case "decorator":
			pending = append(pending, n)
			continue
		case "comment":
			continue
		}
		if slices.Contains(kinds, n.Kind()) {
			m := member{owner: c, name: unquote(n.Field("name").Text()), node: n}
			for _, d := range append(pending, childrenOfKind(n, "decorator")...) {
				m.decorators = append(m.decorators, a.decorator(c.file, d))
			}
			out = append(out, m)
		}
		pending = nil
	}
	a.memberMemo[key] = out
	return out
}

// method finds a method with a body in a class or its parents.
func (a *analysis) method(c *class, name string) (member, bool) {
	for _, t := range a.lineage(c) {
		for _, m := range a.members(t, "method_definition") {
			if m.name == name {
				return m, true
			}
		}
	}
	return member{}, false
}

// schemaName is the name of a type, preceded by folders while several types
// share it.
func (a *analysis) schemaName(c *class) string {
	files := a.names[c.name]
	if len(files) <= 1 {
		return c.name
	}
	parts := strings.Split(strings.TrimSuffix(c.file, path.Ext(c.file)), "/")
	for n := 1; n <= len(parts); n++ {
		suffix := "/" + strings.Join(parts[len(parts)-n:], "/")
		shared := 0
		for _, f := range files {
			if strings.HasSuffix("/"+strings.TrimSuffix(f, path.Ext(f)), suffix) {
				shared++
			}
		}
		if shared == 1 {
			return strings.ReplaceAll(suffix[1:], "/", ".") + "." + c.name
		}
	}
	return c.name
}

const maxDepth = 8
