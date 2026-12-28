package reader

import (
	"cmp"
	"encoding/json"
	"path"
	"slices"
	"strings"
)

// maxConfigDepth bounds chains and cycles of "extends".
const maxConfigDepth = 8

// aliasOptions is what a tsconfig file and those it extends say about
// specifiers.
type aliasOptions struct {
	baseURL  string // folder, when hasBase
	hasBase  bool
	paths    map[string][]string
	pathsDir string // folder of the file that states the paths
}

// compilerOptions reads a configuration file. Extended files of the project
// come first; packages are not read.
func (ix *Index) compilerOptions(file string, depth int) (aliasOptions, bool) {
	var out aliasOptions
	text, ok := ix.TextFile(file)
	if !ok || depth > maxConfigDepth {
		return out, false
	}
	var config struct {
		Extends         json.RawMessage `json:"extends"`
		CompilerOptions struct {
			BaseURL *string             `json:"baseUrl"`
			Paths   map[string][]string `json:"paths"`
		} `json:"compilerOptions"`
	}
	if json.Unmarshal(plainJSON(text), &config) != nil {
		return out, false
	}
	var parents []string
	var one string
	if json.Unmarshal(config.Extends, &one) == nil && one != "" {
		parents = []string{one}
	} else if len(config.Extends) > 0 {
		_ = json.Unmarshal(config.Extends, &parents) // else it extends nothing
	}
	dir := path.Dir(file)
	for _, parent := range parents {
		if !strings.HasPrefix(parent, ".") {
			continue
		}
		target := path.Join(dir, parent)
		if path.Ext(target) != ".json" {
			target += ".json"
		}
		if inherited, ok := ix.compilerOptions(target, depth+1); ok {
			if inherited.hasBase {
				out.baseURL, out.hasBase = inherited.baseURL, true
			}
			if inherited.paths != nil {
				out.paths, out.pathsDir = inherited.paths, inherited.pathsDir
			}
		}
	}
	own := config.CompilerOptions
	if own.BaseURL != nil {
		out.baseURL, out.hasBase = path.Join(dir, *own.BaseURL), true
	}
	if own.Paths != nil {
		out.paths, out.pathsDir = own.Paths, dir
	}
	return out, true
}

// aliased resolves a specifier through the "paths" and "baseUrl" of the
// nearest tsconfig.json, or of a tsconfig.base.json at the root.
func (ix *Index) aliased(from *File, spec string) (*File, bool) {
	for dir := path.Dir(from.Path); ; dir = path.Dir(dir) {
		name := path.Join(dir, "tsconfig.json")
		if _, ok := ix.files[name]; !ok && dir == "." {
			name = "tsconfig.base.json"
		}
		if _, ok := ix.files[name]; ok {
			options, ok := ix.compilerOptions(name, 0)
			if !ok {
				return nil, false
			}
			return ix.alias(options, spec)
		}
		if dir == "." {
			return nil, false
		}
	}
}

func (ix *Index) alias(options aliasOptions, spec string) (*File, bool) {
	base := options.pathsDir
	if options.hasBase {
		base = options.baseURL
	}
	var patterns []string
	for p := range options.paths {
		patterns = append(patterns, p)
	}
	// The longest prefix wins, as in the TypeScript compiler.
	slices.SortFunc(patterns, func(a, b string) int {
		return cmp.Or(cmp.Compare(strings.Index(b+"*", "*"), strings.Index(a+"*", "*")), cmp.Compare(a, b))
	})
	for _, p := range patterns {
		prefix, suffix, wildcard := strings.Cut(p, "*")
		middle := ""
		if wildcard {
			if len(spec) < len(prefix)+len(suffix) || !strings.HasPrefix(spec, prefix) || !strings.HasSuffix(spec, suffix) {
				continue
			}
			middle = spec[len(prefix) : len(spec)-len(suffix)]
		} else if spec != p {
			continue
		}
		for _, target := range options.paths[p] {
			if f, ok := ix.ecmaFile(path.Join(base, strings.Replace(target, "*", middle, 1))); ok {
				return f, true
			}
		}
		return nil, false
	}
	if options.hasBase {
		return ix.ecmaFile(path.Join(base, spec))
	}
	return nil, false
}
