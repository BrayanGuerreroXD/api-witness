package fastapi

import (
	"path"
	"regexp"
	"strings"
)

// requirement is one dependency stated by a build file.
type requirement struct {
	name string // normalised: lower case, "-" for "_" and "."
	spec string // version specifier as written, possibly empty
	line int
}

// isManifest reports whether a file declares Python dependencies.
func isManifest(file string) bool {
	base := path.Base(file)
	return base == "pyproject.toml" || base == "setup.cfg" ||
		strings.HasPrefix(base, "requirements") && strings.HasSuffix(base, ".txt")
}

// requirements reads the dependencies of a build file.
func requirements(file, content string) []requirement {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	switch path.Base(file) {
	case "pyproject.toml":
		return pyproject(lines)
	case "setup.cfg":
		return setupCfg(lines)
	}
	var out []requirement
	for i, line := range lines {
		if r, ok := pep508(line); ok {
			r.line = i + 1
			out = append(out, r)
		}
	}
	return out
}

var requirementLine = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._-]*)\s*(?:\[[^\]]*\])?\s*\(?([^;#)]*)`)

// pep508 reads "name[extra] >=1.0 ; marker".
func pep508(text string) (requirement, bool) {
	m := requirementLine.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return requirement{}, false
	}
	spec := strings.TrimSpace(m[2])
	if i := strings.Index(spec, " --"); i >= 0 { // hashes of pip-compile
		spec = strings.TrimSpace(spec[:i])
	}
	spec = strings.TrimSpace(strings.TrimSuffix(spec, "\\"))
	if spec != "" && !strings.ContainsAny(spec[:1], "=<>~!@") {
		return requirement{}, false
	}
	return requirement{name: normalise(m[1]), spec: spec}, true
}

func normalise(name string) string {
	return strings.NewReplacer("_", "-", ".", "-").Replace(strings.ToLower(name))
}

var (
	tomlString = regexp.MustCompile(`"([^"\\]*)"|'([^']*)'`)
	tomlPair   = regexp.MustCompile(`^["']?([A-Za-z0-9._-]+)["']?\s*=\s*(.*)$`)
	tomlVer    = regexp.MustCompile(`version\s*=\s*["']([^"']*)["']`)
)

// pyproject reads the PEP 621 arrays and the Poetry tables. It is a reader of
// those shapes only, not of all TOML.
func pyproject(lines []string) []requirement {
	var out []requirement
	table, inArray := "", false
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "#") {
			continue
		}
		if !inArray && strings.HasPrefix(line, "[") {
			table = strings.Trim(line, "[] ")
			continue
		}
		poetry := strings.HasPrefix(table, "tool.poetry") && strings.HasSuffix(table, "dependencies")
		m := tomlPair.FindStringSubmatch(line)
		switch {
		case poetry && m != nil:
			spec := ""
			if v := tomlVer.FindStringSubmatch(m[2]); v != nil {
				spec = v[1]
			} else if s := tomlString.FindStringSubmatch(m[2]); s != nil && !strings.HasPrefix(m[2], "{") {
				spec = s[1] + s[2]
			}
			out = append(out, requirement{name: normalise(m[1]), spec: spec, line: i + 1})
		case !inArray && m != nil && strings.HasPrefix(m[2], "[") &&
			(table == "project" && m[1] == "dependencies" || table == "project.optional-dependencies" ||
				table == "dependency-groups"):
			line = m[2]
			fallthrough
		case inArray:
			for _, s := range tomlString.FindAllStringSubmatch(line, -1) {
				if r, ok := pep508(s[1] + s[2]); ok {
					r.line = i + 1
					out = append(out, r)
				}
			}
			// The array ends at a "]" outside the strings.
			inArray = !strings.Contains(tomlString.ReplaceAllString(line, ""), "]")
		}
	}
	return out
}

// setupCfg reads options.install_requires.
func setupCfg(lines []string) []requirement {
	var out []requirement
	inside := false
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if key, value, ok := strings.Cut(line, "="); ok && strings.TrimSpace(key) == "install_requires" {
			inside, line = true, strings.TrimSpace(value)
		} else if inside && line != "" && !strings.HasPrefix(raw, " ") && !strings.HasPrefix(raw, "\t") {
			inside = false
		}
		if r, ok := pep508(line); inside && ok {
			r.line = i + 1
			out = append(out, r)
		}
	}
	return out
}

var versionNumber = regexp.MustCompile(`^\d+(?:\.\d+)*`)

// lowest returns the version a specifier guarantees: an exact pin ("==1.2",
// "1.2" in Poetry) or a lower bound (">=", "~=", "^", "~"). The lower bound is
// the oldest version that may be installed, so a rule that holds for it is
// taken to hold. Upper bounds and exclusions say nothing: "<1.0" alone gives
// no version, and neither does ">1.0".
func lowest(spec string) string {
	for term := range strings.SplitSeq(spec, ",") {
		term = strings.TrimSpace(term)
		for _, operator := range []string{"===", "==", ">=", "~=", "^", "~", "="} {
			if rest, ok := strings.CutPrefix(term, operator); ok {
				term = strings.TrimSpace(rest)
				break
			}
		}
		if v := versionNumber.FindString(term); v != "" {
			return v
		}
	}
	return ""
}
