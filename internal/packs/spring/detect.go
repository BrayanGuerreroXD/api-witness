package spring

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// module is a folder with its own build file.
type module struct {
	dir      string // "" for the root
	artifact string
	// dependencies names modules by artifact or by folder.
	dependencies []string
	spring       bool
	webflux      bool
	version      string // Spring Boot version, "" when unknown
	evidence     knowledge.SourceRef
	security     knowledge.SourceRef
	basePath     string

	// wrapped is set when request bodies are nested under a root element.
	wrapped          bool
	generators       []generator
	generatedSources bool
	baseSource       knowledge.SourceRef
}

var buildFiles = []string{"pom.xml", "build.gradle", "build.gradle.kts"}

// findModules reads the build files of the project.
func findModules(idx *reader.Index) []*module {
	byDir := map[string]*module{}
	var out []*module
	poms := readPoms(idx)
	for _, p := range idx.Files() {
		name := path.Base(p)
		if !slices.Contains(buildFiles, name) || isTestPath(p) {
			continue
		}
		dir := dirOf(p)
		m := byDir[dir]
		if m == nil {
			m = &module{dir: dir}
			byDir[dir] = m
			out = append(out, m)
		}
		if name == "pom.xml" {
			m.readMaven(idx, p, poms)
			m.readGenerators(idx, p, poms[dir])
		} else {
			m.readGradle(idx, p)
			m.readGenerators(idx, p, nil)
		}
	}
	return out
}

func dirOf(p string) string {
	if d := path.Dir(p); d != "." {
		return d
	}
	return ""
}

// moduleOf returns the module with the longest folder that holds a file.
func moduleOf(modules []*module, file string) *module {
	var best *module
	for _, m := range modules {
		if (m.dir == "" || strings.HasPrefix(file, m.dir+"/")) && (best == nil || len(m.dir) > len(best.dir)) {
			best = m
		}
	}
	return best
}

var webImports = []string{"org.springframework.web", "org.springframework.stereotype"}

// detectModules finds the modules that use the framework: by their build file
// and by the imports of their sources.
func detectModules(idx *reader.Index) []*module {
	modules := findModules(idx)
	var fallback *module
	for _, p := range idx.Files() {
		f, ok := idx.File(p)
		if !ok || f.Language != syntax.Java || isTestPath(p) {
			continue
		}
		for _, imp := range f.Imports {
			if !slices.ContainsFunc(webImports, func(w string) bool { return strings.HasPrefix(imp.Module, w) }) {
				continue
			}
			m := moduleOf(modules, p)
			if m == nil {
				if fallback == nil {
					fallback = &module{}
					modules = append(modules, fallback)
				}
				m = fallback
			}
			if !m.spring {
				m.spring = true
				m.evidence = idx.RefLines(p, 1, 1, "")
			}
			if strings.HasPrefix(imp.Module, "org.springframework.web.reactive") && m.evidence.Path == p {
				m.webflux = true
			}
		}
	}
	return modules
}

// Detect returns one entry for each module that uses Spring.
func (Pack) Detect(ctx context.Context, idx *reader.Index) ([]knowledge.Framework, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("detect spring: %w", err)
	}
	var out []knowledge.Framework
	for _, m := range detectModules(idx) {
		if !m.spring {
			continue
		}
		name := "spring-mvc"
		if m.webflux {
			name = "spring-webflux"
		}
		out = append(out, knowledge.Framework{Name: name, Version: m.version, Module: m.dir, Evidence: m.evidence})
	}
	return out, nil
}

// dependency notes what an artifact name says about a module.
func (m *module) dependency(idx *reader.Index, file, artifact string, line int, web, flux *bool) {
	ref := idx.RefLines(file, line, line, "")
	switch artifact {
	case "spring-boot-starter-webflux", "spring-webflux":
		*flux = true
		m.spring, m.evidence = true, ref
	case "spring-boot-starter-web", "spring-webmvc", "spring-boot-starter-webmvc":
		*web = true
		m.spring, m.evidence = true, ref
	}
	security := artifact == "spring-boot-starter-security" || artifact == "spring-boot-starter-oauth2-resource-server" ||
		strings.HasPrefix(artifact, "spring-security-") && artifact != "spring-security-test" &&
			artifact != "spring-security-crypto"
	if security && m.security == (knowledge.SourceRef{}) {
		m.security = ref
	}
}
