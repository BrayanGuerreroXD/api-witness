package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type packageJSON struct {
	Name                 string            `json:"name"`
	Version              string            `json:"version"`
	License              json.RawMessage   `json:"license"`
	Licenses             []legacyLicence   `json:"licenses"`
	Dependencies         map[string]string `json:"dependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
}

type legacyLicence struct {
	Type string `json:"type"`
}

// frontendDependencies returns the packages reachable from the production
// dependencies of the frontend. It returns nothing until node_modules exists.
// Development dependencies are not shipped and are not followed.
func frontendDependencies(dir string) ([]dependency, error) {
	if _, err := os.Stat(filepath.Join(dir, "node_modules")); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("look for frontend dependencies: %w", err)
	}
	root, err := readPackageJSON(dir)
	if err != nil {
		return nil, err
	}

	found := map[string]dependency{}
	seen := map[string]bool{}
	var walk func(from string, pkg packageJSON) error
	walk = func(from string, pkg packageJSON) error {
		wanted := maps.Clone(pkg.Dependencies)
		if wanted == nil {
			wanted = map[string]string{}
		}
		maps.Copy(wanted, pkg.OptionalDependencies)
		for _, name := range slices.Sorted(maps.Keys(wanted)) {
			at, ok := resolvePackage(from, name)
			if !ok {
				// Optional packages for other platforms are not installed.
				if _, optional := pkg.OptionalDependencies[name]; optional {
					continue
				}
				return fmt.Errorf("frontend package %q is not installed", name)
			}
			if seen[at] {
				continue
			}
			seen[at] = true
			child, err := readPackageJSON(at)
			if err != nil {
				return err
			}
			dep, err := readDependency(name, child.Version, at)
			if err != nil {
				return err
			}
			// The declared expression decides; the files feed the notices.
			dep.licences = declared(child)
			found[name+"@"+child.Version] = dep
			if err := walk(at, child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(dir, root); err != nil {
		return nil, err
	}

	var deps []dependency
	for _, key := range slices.Sorted(maps.Keys(found)) {
		deps = append(deps, found[key])
	}
	return deps, nil
}

func readPackageJSON(dir string) (packageJSON, error) {
	var pkg packageJSON
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return pkg, fmt.Errorf("read package: %w", err)
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return pkg, fmt.Errorf("parse %s: %w", filepath.Join(dir, "package.json"), err)
	}
	return pkg, nil
}

// resolvePackage finds an installed package the way Node does: in the
// node_modules of the requiring directory, then of its parents. Links are
// followed so that pnpm's layout resolves.
func resolvePackage(from, name string) (string, bool) {
	for dir := from; ; dir = filepath.Dir(dir) {
		candidate := filepath.Join(dir, "node_modules", filepath.FromSlash(name))
		if _, err := os.Stat(filepath.Join(candidate, "package.json")); err == nil {
			return followLink(candidate), true
		}
		if filepath.Dir(dir) == dir {
			return "", false
		}
	}
}

// followLink returns the target of a symbolic link or Windows junction, and
// the path itself otherwise. filepath.EvalSymlinks does not follow junctions.
func followLink(path string) string {
	target, err := os.Readlink(path)
	if err != nil {
		return path
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(path), target)
	}
	return filepath.Clean(target)
}

var spdxOperator = regexp.MustCompile(`\s+(OR|AND)\s+`)

// declared maps a package's declared SPDX expression to the identifiers used
// here. A choice (OR) keeps one allowed option; a conjunction (AND) keeps all
// terms. It returns nil when the declaration cannot be read.
func declared(pkg packageJSON) []string {
	var expression string
	if err := json.Unmarshal(pkg.License, &expression); err != nil {
		var object legacyLicence
		if json.Unmarshal(pkg.License, &object) == nil {
			expression = object.Type
		}
	}
	if expression == "" && len(pkg.Licenses) == 1 {
		expression = pkg.Licenses[0].Type
	}
	expression = strings.Trim(strings.TrimSpace(expression), "()")
	// Nested expressions are left for a person to decide.
	if expression == "" || strings.ContainsAny(expression, "()") {
		return nil
	}

	operators := spdxOperator.FindAllStringSubmatch(expression, -1)
	terms := spdxOperator.Split(expression, -1)
	ids := make([]string, len(terms))
	for i, term := range terms {
		ids[i] = spdxID(term)
	}
	if len(operators) == 0 {
		return ids
	}
	for _, op := range operators[1:] {
		if op[1] != operators[0][1] {
			return nil
		}
	}
	if operators[0][1] == "OR" {
		for _, id := range ids {
			if acceptable([]string{id}) {
				return []string{id}
			}
		}
	}
	return ids
}

// spdxID maps one SPDX identifier to the family name used by classify. An
// identifier that is not allowed is returned unchanged.
func spdxID(term string) string {
	switch term {
	case "MIT", "ISC", "Apache-2.0", "Unlicense":
		return term
	case "BSD-2-Clause", "BSD-3-Clause", "0BSD":
		return "BSD"
	case "CC0-1.0":
		return "CC0"
	}
	return term
}
