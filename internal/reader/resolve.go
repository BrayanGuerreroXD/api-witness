package reader

import (
	"cmp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// maxImportDepth bounds chains and cycles of re-exports.
const maxImportDepth = 8

// Resolve returns the declaration that name refers to in a file. It searches
// the types and top-level names of the file, its imports, the Java package,
// wildcard imports and then the members declared in the file. Name may be
// dotted, such as "Status.ACTIVE", and type arguments are ignored. A name
// imported from a library does not resolve.
func (ix *Index) Resolve(fromFile, name string) (Symbol, bool) {
	f, ok := ix.files[fromFile]
	if i := strings.IndexAny(name, "<[?("); i >= 0 {
		name = name[:i]
	}
	name = strings.TrimSpace(name)
	if !ok || name == "" || f.Language == "" {
		return Symbol{}, false
	}
	if s, ok := ix.inFile(f, f.qualify(name)); ok {
		return s, true
	}
	for _, s := range f.Symbols {
		if s.Name == name && s.Kind.isType() {
			return s, true
		}
	}
	// "Outer.member" declared in this file.
	head, rest, dotted := strings.Cut(name, ".")
	if dotted {
		for _, s := range f.Symbols {
			if s.Name == head && s.Kind.isType() {
				return ix.Symbol(s.Qualified + "." + rest)
			}
		}
	}

	// The longest local name that starts the wanted one wins.
	var best *Import
	for i, imp := range f.Imports {
		if imp.Local != "" && !imp.Reexport && (name == imp.Local || strings.HasPrefix(name, imp.Local+".")) &&
			(best == nil || len(imp.Local) > len(best.Local)) {
			best = &f.Imports[i]
		}
	}
	if best != nil {
		return ix.imported(f, *best, strings.TrimPrefix(name[len(best.Local):], "."), 0)
	}

	if f.Language == syntax.Java && f.Package != "" {
		if s, ok := ix.Symbol(f.Package + "." + name); ok {
			return s, true
		}
	}
	for _, imp := range f.Imports {
		if !imp.Wildcard || imp.Reexport {
			continue
		}
		if f.Language == syntax.Java {
			if s, ok := ix.Symbol(imp.Module + "." + name); ok {
				return s, true
			}
		} else if target, ok := ix.module(f, imp.Module); ok {
			if s, ok := ix.exported(target, name, 0); ok {
				return s, true
			}
		}
	}
	if f.Language == syntax.Java {
		if s, ok := ix.Symbol(name); ok { // written in full
			return s, true
		}
	}
	for _, s := range f.Symbols {
		if s.Name == name {
			return s, true
		}
	}
	return Symbol{}, false
}

// inFile returns the first declaration of a file with a qualified name.
func (ix *Index) inFile(f *File, qualified string) (Symbol, bool) {
	for _, s := range ix.symbols[qualified] {
		if s.File == f.Path {
			return s, true
		}
	}
	return Symbol{}, false
}

func join(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + "." + b
}

// imported follows one import of f to "rest" below what it brings in.
func (ix *Index) imported(f *File, imp Import, rest string, depth int) (Symbol, bool) {
	if depth > maxImportDepth {
		return Symbol{}, false
	}
	if f.Language == syntax.Java {
		return ix.Symbol(join(join(imp.Module, imp.Name), rest))
	}
	if imp.Module == "" { // a local name exported under another one
		s, ok := ix.inFile(f, f.qualify(join(imp.Name, rest)))
		if ok {
			return s, true
		}
		return ix.exported(f, join(imp.Name, rest), depth+1)
	}
	target, found := ix.module(f, imp.Module)
	if f.Language == syntax.Python {
		if found {
			if s, ok := ix.exported(target, join(imp.Name, rest), depth+1); ok {
				return s, true
			}
		}
		if imp.Name != "" && rest != "" { // the imported name is a submodule
			module := imp.Module + "." + imp.Name
			if strings.HasSuffix(imp.Module, ".") {
				module = imp.Module + imp.Name
			}
			if sub, ok := ix.module(f, module); ok {
				return ix.exported(sub, rest, depth+1)
			}
		}
		return Symbol{}, false
	}
	if !found {
		return Symbol{}, false
	}
	switch {
	case imp.Name == "default":
		return ix.exported(target, join(target.Default, rest), depth+1)
	case imp.Name == "" && rest == "":
		return ix.exported(target, target.Default, depth+1)
	default:
		return ix.exported(target, join(imp.Name, rest), depth+1)
	}
}

// exported finds a name among what a Python or ECMA module offers: its
// declarations, then what it imports or exports again.
func (ix *Index) exported(f *File, name string, depth int) (Symbol, bool) {
	if name == "" || depth > maxImportDepth {
		return Symbol{}, false
	}
	if s, ok := ix.inFile(f, f.qualify(name)); ok {
		return s, true
	}
	head, rest, _ := strings.Cut(name, ".")
	for _, imp := range f.Imports {
		if imp.Local == head {
			return ix.imported(f, imp, rest, depth+1)
		}
	}
	for _, imp := range f.Imports {
		if !imp.Wildcard {
			continue
		}
		if target, ok := ix.module(f, imp.Module); ok {
			if s, ok := ix.exported(target, name, depth+1); ok {
				return s, true
			}
		}
	}
	return Symbol{}, false
}

// Implementations returns the classes, records and enums of the project that
// extend or implement the named type, directly or not, sorted by qualified
// name. Abstract classes are followed but not returned.
func (ix *Index) Implementations(qualified string) []Symbol {
	ix.childOnce.Do(func() {
		ix.children = map[string][]Symbol{}
		for _, path := range ix.paths {
			for _, s := range ix.files[path].Symbols {
				for _, super := range s.Supertypes {
					if parent, ok := ix.Resolve(path, super); ok {
						ix.children[parent.Qualified] = append(ix.children[parent.Qualified], s)
					}
				}
			}
		}
	})
	var out []Symbol
	seen := map[string]bool{qualified: true}
	for queue := []string{qualified}; len(queue) > 0; queue = queue[1:] {
		for _, s := range ix.children[queue[0]] {
			if seen[s.Qualified] {
				continue
			}
			seen[s.Qualified] = true
			queue = append(queue, s.Qualified)
			if s.Kind != KindInterface && !s.Abstract {
				out = append(out, s)
			}
		}
	}
	slices.SortFunc(out, func(a, b Symbol) int {
		return cmp.Or(cmp.Compare(a.Qualified, b.Qualified), cmp.Compare(a.File, b.File))
	})
	return out
}
