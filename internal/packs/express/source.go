package express

import (
	"path"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

type node = syntax.Node

// file is one source file of the project with what it offers to others.
type file struct {
	path    string
	root    node
	exports map[string]export
	stars   []string
}

// export is one name a file offers: an expression of the file, or a name of
// another module.
type export struct {
	node       node
	spec, name string
}

var extensions = []string{".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs"}

func (a *analysis) file(p string) *file {
	if f, ok := a.files[p]; ok {
		return f
	}
	src, ok := a.idx.File(p)
	if !ok || src.Tree == nil || src.Language == "" || testPath.MatchString(p) {
		a.files[p] = nil
		return nil
	}
	f := &file{path: p, root: src.Tree.Root(), exports: map[string]export{}}
	a.files[p] = f
	f.readExports()
	return f
}

func (f *file) readExports() {
	for _, n := range f.root.NamedChildren() {
		switch n.Kind() {
		case "export_statement":
			f.exportStatement(n)
		case "expression_statement":
			f.commonExport(child(n, "assignment_expression"))
		}
	}
}

func (f *file) exportStatement(n node) {
	spec := literal(n.Field("source"))
	isDefault := !child(n, "default").IsZero()
	if d := n.Field("declaration"); !d.IsZero() {
		for name, value := range declared(d) {
			f.exports[name] = export{node: value}
			if isDefault {
				f.exports["default"] = export{node: value}
			}
		}
		return
	}
	if v := n.Field("value"); !v.IsZero() {
		f.exports["default"] = export{node: v}
		return
	}
	clause := child(n, "export_clause")
	for _, s := range clause.NamedChildren() {
		name := s.Field("name")
		local := s.Field("alias").Text()
		if local == "" {
			local = name.Text()
		}
		if spec != "" {
			f.exports[local] = export{spec: spec, name: name.Text()}
		} else {
			f.exports[local] = export{node: name}
		}
	}
	if clause.IsZero() && spec != "" {
		f.stars = append(f.stars, spec)
	}
}

// commonExport records "module.exports = x" and "exports.name = x".
func (f *file) commonExport(n node) {
	left, right := n.Field("left").Text(), n.Field("right")
	for right.Kind() == "assignment_expression" {
		right = right.Field("right")
	}
	switch {
	case left == "module.exports":
		f.exports["default"] = export{node: right}
	case strings.HasPrefix(left, "exports.") || strings.HasPrefix(left, "module.exports."):
		f.exports[left[strings.LastIndex(left, ".")+1:]] = export{node: right}
	}
}

// declared returns the names a declaration introduces with their values.
func declared(d node) map[string]node {
	out := map[string]node{}
	switch d.Kind() {
	case "function_declaration", "generator_function_declaration", "class_declaration", "abstract_class_declaration":
		out[d.Field("name").Text()] = d
	case "lexical_declaration", "variable_declaration":
		for _, v := range d.NamedChildren() {
			if v.Kind() == "variable_declarator" && v.Field("name").Kind() == "identifier" {
				out[v.Field("name").Text()] = v.Field("value")
			}
		}
	}
	return out
}

// module finds the project file a specifier names.
func (a *analysis) module(from *file, spec string) *file {
	if spec != "." && spec != ".." && !strings.HasPrefix(spec, "./") && !strings.HasPrefix(spec, "../") {
		return a.aliased(from, spec)
	}
	return a.sourceFile(path.Join(path.Dir(from.path), spec))
}

// sourceFile finds the file of a path: itself, with an extension, or the index
// of a folder.
func (a *analysis) sourceFile(base string) *file {
	stems := []string{base}
	if ext := path.Ext(base); slices.Contains(extensions, ext) {
		if f := a.file(base); f != nil {
			return f
		}
		stems = append(stems, strings.TrimSuffix(base, ext))
	}
	for _, stem := range stems {
		for _, ext := range extensions {
			if f := a.file(stem + ext); f != nil {
				return f
			}
		}
	}
	for _, ext := range extensions {
		if f := a.file(path.Join(base, "index"+ext)); f != nil {
			return f
		}
	}
	return nil
}

// child returns the first child of one of the kinds.
func child(n node, kinds ...string) node {
	for _, c := range n.Children() {
		if slices.Contains(kinds, c.Kind()) {
			return c
		}
	}
	return node{}
}

// literal returns the content of a string literal, "" for anything else.
func literal(n node) string {
	if n.Kind() != "string" {
		return ""
	}
	return strings.Trim(n.Text(), "\"'`")
}

func arguments(call node) []node {
	var out []node
	for _, c := range call.Field("arguments").NamedChildren() {
		if c.Kind() != "comment" {
			out = append(out, c)
		}
	}
	return out
}

var functionKinds = []string{
	"arrow_function", "function_expression", "function", "function_declaration",
	"method_definition", "generator_function", "generator_function_declaration",
}

func isFunction(n node) bool { return slices.Contains(functionKinds, n.Kind()) }

func isAsync(fn node) bool { return !child(fn, "async").IsZero() }

// parameters returns the parameter patterns of a function with their nodes.
func parameters(fn node) []node {
	if p := fn.Field("parameter"); !p.IsZero() {
		return []node{p}
	}
	var out []node
	for _, c := range fn.Field("parameters").NamedChildren() {
		if c.Kind() != "comment" {
			out = append(out, c)
		}
	}
	return out
}

// pattern returns the name pattern, default value and type of a parameter.
func pattern(p node) (name, fallback, typ node) {
	switch p.Kind() {
	case "required_parameter", "optional_parameter":
		return p.Field("pattern"), p.Field("value"), p.Field("type")
	case "assignment_pattern":
		return p.Field("left"), p.Field("right"), node{}
	}
	return p, node{}, node{}
}

// each visits a node and all below it until the function returns false.
func each(n node, visit func(node) bool) {
	if n.IsZero() || !visit(n) {
		return
	}
	for _, c := range n.NamedChildren() {
		each(c, visit)
	}
}
