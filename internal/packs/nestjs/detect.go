package nestjs

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

var corePackages = []string{"@nestjs/core", "@nestjs/common"}

// Detect returns one entry for each package.json that depends on NestJS. A
// project whose code imports it without saying so has no version.
func (Pack) Detect(ctx context.Context, idx *reader.Index) ([]knowledge.Framework, error) {
	var out []knowledge.Framework
	for _, file := range idx.Files() {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("detect nestjs: %w", err)
		}
		if path.Base(file) != "package.json" || isTestFile(file) {
			continue
		}
		content, _ := idx.TextFile(file)
		var manifest struct {
			Dependencies     map[string]string `json:"dependencies"`
			PeerDependencies map[string]string `json:"peerDependencies"`
		}
		if json.Unmarshal([]byte(content), &manifest) != nil {
			continue
		}
		for _, name := range corePackages {
			spec, ok := manifest.Dependencies[name]
			if !ok {
				spec, ok = manifest.PeerDependencies[name]
			}
			if !ok {
				continue
			}
			line := lineOf(content, `"`+name+`"`)
			out = append(out, knowledge.Framework{
				Name: framework, Version: lowest(spec), Module: folder(file), Evidence: idx.RefLines(file, line, line, ""),
			})
			break
		}
	}
	if len(out) == 0 {
		for _, file := range idx.Files() {
			f, ok := idx.File(file)
			if ok && !isTestFile(file) && slices.ContainsFunc(f.Imports, func(i reader.Import) bool {
				return slices.Contains(corePackages, i.Module)
			}) {
				out = append(out, knowledge.Framework{Name: framework, Evidence: idx.RefLines(file, 1, 1, "")})
				break
			}
		}
	}
	return out, nil
}

// folder is the module folder of a file, empty at the root.
func folder(file string) string {
	if dir := path.Dir(file); dir != "." {
		return dir
	}
	return ""
}

func lineOf(content, text string) int {
	before, _, _ := strings.Cut(content, text)
	return strings.Count(before, "\n") + 1
}

// lowest returns the version a specifier such as "^11.2.0" starts at.
func lowest(spec string) string {
	spec = strings.TrimLeft(strings.TrimSpace(spec), "^~>=v ")
	if spec == "" || spec[0] < '0' || spec[0] > '9' {
		return ""
	}
	if i := strings.IndexAny(spec, " |"); i >= 0 {
		spec = spec[:i]
	}
	return strings.TrimSuffix(strings.ReplaceAll(spec, ".x", ""), ".*")
}

// versionOf returns the version of the nearest package above a file.
func (a *analysis) versionOf(file string) string {
	best, version := -1, ""
	for _, f := range a.frameworks {
		if (f.Module == "" || strings.HasPrefix(file, f.Module+"/")) && len(f.Module) > best {
			best, version = len(f.Module), f.Version
		}
	}
	return version
}

// isTestFile reports test code, which is never part of the API (RD-13).
func isTestFile(file string) bool {
	name := path.Base(file)
	if strings.Contains(name, ".spec.") || strings.Contains(name, ".test.") || strings.Contains(name, ".e2e-spec.") {
		return true
	}
	for _, dir := range strings.Split(path.Dir(file), "/") {
		if dir == "test" || dir == "tests" || dir == "__tests__" || dir == "__mocks__" || dir == "e2e" {
			return true
		}
	}
	return false
}
