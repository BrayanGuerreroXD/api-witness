package express

import (
	"encoding/json"
	"path"
	"regexp"
	"strings"
)

var jsonNoise = regexp.MustCompile(`("(?:\\.|[^"\\])*")|//[^\n]*|/\*(?s:.*?)\*/|,(\s*[}\]])`)

// aliased resolves a specifier through the literal "paths" and "baseUrl" of
// the nearest tsconfig.json.
func (a *analysis) aliased(from *file, spec string) *file {
	for dir := path.Dir(from.path); ; dir = path.Dir(dir) {
		text, ok := a.idx.TextFile(path.Join(dir, "tsconfig.json"))
		if !ok {
			if dir == "." {
				return nil
			}
			continue
		}
		var config struct {
			CompilerOptions struct {
				BaseURL *string             `json:"baseUrl"`
				Paths   map[string][]string `json:"paths"`
			} `json:"compilerOptions"`
		}
		if json.Unmarshal([]byte(jsonNoise.ReplaceAllString(text, "$1$2")), &config) != nil {
			return nil
		}
		options := config.CompilerOptions
		base := dir
		if options.BaseURL != nil {
			base = path.Join(dir, *options.BaseURL)
		}
		longest, targets, middle := -1, []string(nil), ""
		for pattern, to := range options.Paths {
			prefix, suffix, wildcard := strings.Cut(pattern, "*")
			matched := spec == pattern || wildcard && len(spec) >= len(prefix)+len(suffix) &&
				strings.HasPrefix(spec, prefix) && strings.HasSuffix(spec, suffix)
			if matched && len(prefix) > longest {
				longest, targets, middle = len(prefix), to, ""
				if wildcard {
					middle = spec[len(prefix) : len(spec)-len(suffix)]
				}
			}
		}
		for _, target := range targets {
			if f := a.sourceFile(path.Join(base, strings.Replace(target, "*", middle, 1))); f != nil {
				return f
			}
		}
		if longest < 0 && options.BaseURL != nil {
			return a.sourceFile(path.Join(base, spec))
		}
		return nil
	}
}
