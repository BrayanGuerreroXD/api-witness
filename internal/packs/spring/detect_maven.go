package spring

import (
	"encoding/xml"
	"path"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

// xmlValue is the text of one element and the line it starts on.
type xmlValue struct {
	text string
	line int
}

// pom holds the leaf elements of a pom.xml, keyed by their path, and one group
// of fields for each dependency or plugin.
type pom struct {
	file   string
	values map[string]xmlValue
	blocks []map[string]xmlValue
}

func readPoms(idx *reader.Index) map[string]*pom {
	out := map[string]*pom{}
	for _, p := range idx.Files() {
		if path.Base(p) != "pom.xml" || isTestPath(p) {
			continue
		}
		if text, ok := idx.TextFile(p); ok {
			out[dirOf(p)] = parsePom(p, text)
		}
	}
	return out
}

func parsePom(file, text string) *pom {
	out := &pom{file: file, values: map[string]xmlValue{}}
	d := xml.NewDecoder(strings.NewReader(text))
	var stack []string
	var block map[string]xmlValue
	for {
		offset := d.InputOffset()
		token, err := d.Token()
		if err != nil {
			return out // what could be read
		}
		switch t := token.(type) {
		case xml.StartElement:
			stack = append(stack, t.Name.Local)
			if t.Name.Local == "dependency" || t.Name.Local == "plugin" {
				block = map[string]xmlValue{}
				out.blocks = append(out.blocks, block)
				if slices.Contains(stack, "dependencyManagement") || t.Name.Local == "dependency" && slices.Contains(stack, "plugin") {
					block["managed"] = xmlValue{}
				}
			}
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			if t.Name.Local == "dependency" || t.Name.Local == "plugin" {
				block = nil
			}
		case xml.CharData:
			value := strings.TrimSpace(string(t))
			if value == "" || len(stack) == 0 {
				continue
			}
			v := xmlValue{value, strings.Count(text[:offset], "\n") + 1}
			out.values[strings.Join(stack, "/")] = v
			// What a dependency excludes is not what it names.
			if block != nil && len(stack) > 1 && !slices.Contains(stack, "exclusions") {
				block[stack[len(stack)-1]] = v
			}
		}
	}
}

// expand replaces "${name}" from a pom and the project poms above it.
func expand(poms map[string]*pom, dir, value string) string {
	name, ok := strings.CutPrefix(value, "${")
	if !ok {
		return value
	}
	name = strings.TrimSuffix(name, "}")
	for {
		if p := poms[dir]; p != nil {
			if v, ok := p.values["project/properties/"+name]; ok && !strings.HasPrefix(v.text, "${") {
				return v.text
			}
		}
		if dir == "" {
			return ""
		}
		dir = dirOf(dir)
	}
}

// bootVersion finds the version in a pom: the parent, the BOM, the plugin or
// a property, following parent poms of the project.
func bootVersion(poms map[string]*pom, dir string, seen int) string {
	p := poms[dir]
	if p != nil {
		if p.values["project/parent/artifactId"].text == "spring-boot-starter-parent" {
			return expand(poms, dir, p.values["project/parent/version"].text)
		}
		for _, b := range p.blocks {
			artifact := b["artifactId"].text
			if artifact == "spring-boot-dependencies" || artifact == "spring-boot-maven-plugin" {
				if v := expand(poms, dir, b["version"].text); v != "" {
					return v
				}
			}
		}
		for _, name := range []string{"spring-boot.version", "spring.boot.version", "springboot.version"} {
			if v, ok := p.values["project/properties/"+name]; ok {
				return v.text
			}
		}
	}
	if dir == "" || seen > maxConstantDepth {
		return ""
	}
	return bootVersion(poms, dirOf(dir), seen+1)
}

func (m *module) readMaven(idx *reader.Index, file string, poms map[string]*pom) {
	p := poms[m.dir]
	if p == nil {
		return
	}
	m.artifact = p.values["project/artifactId"].text
	m.dependencies = mavenDependencies(poms, m.dir)
	var web, flux bool
	for _, b := range p.blocks {
		m.dependency(idx, file, b["artifactId"].text, b["artifactId"].line, &web, &flux)
	}
	m.webflux = flux && !web
	m.version = bootVersion(poms, m.dir, 0)
	if !m.spring {
		for key, v := range p.values {
			if strings.HasSuffix(key, "groupId") && strings.HasPrefix(v.text, "org.springframework") &&
				(m.evidence.StartLine == 0 || v.line < m.evidence.StartLine) {
				m.spring, m.evidence = true, idx.RefLines(file, v.line, v.line, "")
			}
		}
	}
}

// mavenDependencies lists what a module and the poms above it declare for the
// running program.
func mavenDependencies(poms map[string]*pom, dir string) []string {
	var out []string
	for {
		if p := poms[dir]; p != nil {
			for _, b := range p.blocks {
				_, managed := b["managed"]
				_, isDependency := b["groupId"]
				if isDependency && !managed && b["scope"].text != "test" {
					out = append(out, b["artifactId"].text)
				}
			}
		}
		if dir == "" {
			return out
		}
		dir = dirOf(dir)
	}
}
