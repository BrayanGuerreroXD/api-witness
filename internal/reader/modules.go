package reader

import (
	"path"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

var ecmaExtensions = []string{".ts", ".tsx", ".d.ts", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs"}

// module returns the file a Python module or ECMA specifier names, as seen
// from a file.
func (ix *Index) module(from *File, spec string) (*File, bool) {
	if from.Language == syntax.Python {
		return ix.pythonModule(from, spec)
	}
	if spec == "." || spec == ".." || strings.HasPrefix(spec, "./") || strings.HasPrefix(spec, "../") {
		return ix.ecmaFile(path.Join(path.Dir(from.Path), spec))
	}
	return ix.aliased(from, spec)
}

func (ix *Index) first(candidates ...string) (*File, bool) {
	for _, c := range candidates {
		if f, ok := ix.files[c]; ok {
			return f, true
		}
	}
	return nil, false
}

// ecmaFile finds the file of a specifier path: itself, with an extension, or
// the index of a folder. A ".js" path may name a TypeScript source.
func (ix *Index) ecmaFile(base string) (*File, bool) {
	if f, ok := ix.files[base]; ok && f.Language != "" {
		return f, true
	}
	stems := []string{base}
	switch ext := path.Ext(base); ext {
	case ".js", ".jsx", ".mjs", ".cjs":
		stems = append(stems, strings.TrimSuffix(base, ext))
	}
	var candidates []string
	for _, stem := range stems {
		for _, ext := range ecmaExtensions {
			candidates = append(candidates, stem+ext)
		}
	}
	for _, ext := range ecmaExtensions {
		candidates = append(candidates, path.Join(base, "index"+ext))
	}
	return ix.first(candidates...)
}

// Module returns the path of the file a specifier names, as seen from a file.
func (ix *Index) Module(fromFile, spec string) (string, bool) {
	from, ok := ix.files[fromFile]
	if !ok {
		return "", false
	}
	target, ok := ix.module(from, spec)
	if !ok {
		return "", false
	}
	return target.Path, true
}

// plainJSON removes the comments and trailing commas that tsconfig allows.
func plainJSON(text string) []byte {
	out := make([]byte, 0, len(text))
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == '"':
			start := i
			for i++; i < len(text) && text[i] != '"'; i++ {
				if text[i] == '\\' {
					i++
				}
			}
			out = append(out, text[start:min(i+1, len(text))]...)
		case strings.HasPrefix(text[i:], "//"):
			for i+1 < len(text) && text[i+1] != '\n' {
				i++
			}
		case strings.HasPrefix(text[i:], "/*"):
			end := strings.Index(text[i+2:], "*/")
			if end < 0 {
				return out
			}
			i += end + 3
		case c == '}' || c == ']':
			trimmed := strings.TrimRight(string(out), " \t\r\n")
			out = append(out[:0], strings.TrimSuffix(trimmed, ",")...)
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out
}

// pythonModule finds a module. A relative name starts at the folder of the
// file. An absolute one may start at the root, at "src" or at any folder above
// the file; the closest to the file wins.
func (ix *Index) pythonModule(from *File, spec string) (*File, bool) {
	name := strings.TrimLeft(spec, ".")
	rel := strings.ReplaceAll(name, ".", "/")
	candidates := func(base string) []string {
		if base == "" || base == "." {
			return []string{"__init__.py"}
		}
		return []string{base + ".py", base + "/__init__.py"}
	}
	if dots := len(spec) - len(name); dots > 0 {
		dir := path.Dir(from.Path)
		for range dots - 1 {
			dir = path.Dir(dir)
		}
		return ix.first(candidates(path.Join(dir, rel))...)
	}
	for dir := path.Dir(from.Path); dir != "."; dir = path.Dir(dir) {
		if f, ok := ix.first(candidates(dir + "/" + rel)...); ok {
			return f, true
		}
	}
	return ix.first(append(candidates(rel), candidates("src/"+rel)...)...)
}
