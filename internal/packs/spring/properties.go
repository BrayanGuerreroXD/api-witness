package spring

import (
	"path"
	"slices"
	"strings"

	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/yamlguard"
)

// setting is one configuration value.
type setting struct {
	value   string
	line    int
	file    string
	profile bool // applies only under a profile
}

// loadModules finds the modules of the project.
func (a *analysis) loadModules() {
	a.modules = detectModules(a.idx)
	if len(a.modules) == 0 {
		a.modules = []*module{{}}
	}
}

func (a *analysis) module(file string) *module {
	if m := moduleOf(a.modules, file); m != nil {
		return m
	}
	return &module{}
}

// relaxed is the form under which the framework matches property names.
func relaxed(key string) string {
	return strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(key))
}

// settings reads the application configuration files of a module.
func (a *analysis) settings(m *module) map[string][]setting {
	out := map[string][]setting{}
	for _, p := range a.idx.Files() {
		dir, name := dirOf(p), path.Base(p)
		ext := path.Ext(name)
		stem := strings.TrimSuffix(name, ext)
		inPlace := dir == path.Join(m.dir, "src/main/resources") || dir == path.Join(m.dir, "src/main/resources/config") ||
			dir == path.Join(m.dir, "config")
		if !inPlace || !slices.Contains([]string{".properties", ".yml", ".yaml"}, ext) ||
			stem != "application" && !strings.HasPrefix(stem, "application-") {
			continue
		}
		text, ok := a.idx.TextFile(p)
		if !ok {
			continue
		}
		var docs []map[string]setting
		if ext == ".properties" {
			docs = readProperties(text)
		} else {
			docs = readYAML(text)
		}
		for _, doc := range docs {
			_, onProfile := doc[relaxed("spring.config.activate.on-profile")]
			_, legacy := doc["spring.profiles"]
			for key, s := range doc {
				s.file, s.profile = p, stem != "application" || onProfile || legacy
				out[key] = append(out[key], s)
			}
		}
	}
	return out
}

func readProperties(text string) []map[string]setting {
	docs := []map[string]setting{{}}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "#---" || line == "!---" {
			docs = append(docs, map[string]setting{})
		}
		at := strings.IndexAny(line, "=:")
		if at < 0 || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		key := relaxed(strings.TrimSpace(line[:at]))
		docs[len(docs)-1][key] = setting{value: strings.TrimSpace(line[at+1:]), line: i + 1}
	}
	return docs
}

// readYAML flattens each document. A file that cannot be parsed yields nothing.
func readYAML(text string) []map[string]setting {
	// The file is part of the analysed repository and may be hostile.
	if yamlguard.Check(text) != nil {
		return nil
	}
	file, err := parser.ParseBytes([]byte(text), 0)
	if err != nil {
		return nil
	}
	var docs []map[string]setting
	for _, d := range file.Docs {
		doc := map[string]setting{}
		flatten(d.Body, "", doc)
		docs = append(docs, doc)
	}
	return docs
}

func flatten(n ast.Node, prefix string, out map[string]setting) {
	switch v := n.(type) {
	case *ast.MappingNode:
		for _, value := range v.Values {
			flatten(value, prefix, out)
		}
	case *ast.MappingValueNode:
		key := v.Key.GetToken().Value
		if prefix != "" {
			key = prefix + "." + key
		}
		flatten(v.Value, key, out)
	case ast.ScalarNode:
		t := n.GetToken()
		if prefix != "" && t != nil && t.Position != nil {
			out[relaxed(prefix)] = setting{value: t.Value, line: t.Position.Line}
		}
	}
}

// loadProperties sets the base path of each module. A value that depends on a
// profile or on the environment is left out and reported.
func (a *analysis) loadProperties() {
	for _, m := range a.modules {
		all := a.settings(m)
		a.jackson(m, all)
		keys := []string{"server.servlet.context-path", "server.context-path", "spring.mvc.servlet.path"}
		if m.webflux {
			keys = []string{"spring.webflux.base-path"}
		}
		for _, key := range keys {
			a.basePath(m, key, all[relaxed(key)])
		}
	}
}

func (a *analysis) basePath(m *module, key string, found []setting) {
	var base, differs *setting
	for i := range found {
		if !found[i].profile {
			base = &found[i]
		}
	}
	for i := range found {
		if found[i].profile && (base == nil || found[i].value != base.value) {
			differs = &found[i]
			break
		}
	}
	report := func(s *setting, why string) {
		a.gap(knowledge.GapDynamicRoute, key, why, "", a.idx.RefLines(s.file, s.line, s.line, key))
	}
	switch {
	case differs != nil:
		report(differs, "The base path depends on the active profile; it is left out of the paths.")
	case base == nil:
	case strings.Contains(base.value, "${"):
		report(base, "The base path comes from a placeholder; it is left out of the paths.")
	default:
		m.basePath = joinPaths(m.basePath, base.value)
		m.baseSource = a.idx.RefLines(base.file, base.line, base.line, key)
	}
}

// jackson reads the settings that change the shape of every JSON body.
func (a *analysis) jackson(m *module, all map[string][]setting) {
	report := func(key, why string, enabled func(string) bool) bool {
		for _, s := range all[relaxed(key)] {
			if enabled(s.value) {
				a.unsupported(key, why, "", a.idx.RefLines(s.file, s.line, s.line, key))
				return true
			}
		}
		return false
	}
	on := func(v string) bool { return strings.EqualFold(v, "true") }
	m.wrapped = report("spring.jackson.deserialization.unwrap-root-value",
		"Request bodies are wrapped in a root element; their content is not placed in it.", on)
	report("spring.jackson.serialization.wrap-root-value",
		"Responses are wrapped in a root element that the schemas do not show.", on)
	report("spring.jackson.property-naming-strategy",
		"A naming strategy changes the property names.", func(v string) bool { return v != "" })
}
