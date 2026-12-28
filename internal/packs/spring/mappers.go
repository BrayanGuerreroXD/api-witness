package spring

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

var mapperNamespace = regexp.MustCompile(`<mapper\s+namespace\s*=\s*"([\w.$]+)"`)

// loadNamespaces reads the interfaces that mapper files implement.
func (a *analysis) loadNamespaces() {
	for _, p := range a.idx.Files() {
		if path.Ext(p) != ".xml" || isTestPath(p) {
			continue
		}
		if text, ok := a.idx.TextFile(p); ok {
			for _, match := range mapperNamespace.FindAllStringSubmatch(text, -1) {
				a.namespaces[strings.ReplaceAll(match[1], "$", ".")] = true
			}
		}
	}
}

// loadMapperScans reads the packages whose interfaces a mapper scan implements.
func (a *analysis) loadMapperScans() {
	a.scanned = nil
	for _, c := range a.ordered {
		an, ok := c.anns.find("MapperScan")
		if !ok {
			continue
		}
		var names []string
		for _, key := range []string{"value", "basePackages"} {
			value, ok := an.args[key]
			if !ok {
				continue
			}
			for _, n := range elements(value) {
				if s, _, ok := a.text(c, n, 0); ok {
					names = append(names, strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(",; ", r) })...)
				}
			}
		}
		if value, ok := an.args["basePackageClasses"]; ok {
			for _, n := range elements(value) {
				if marker := a.resolve(c.file, strings.TrimSuffix(n.Text(), ".class")); marker != nil {
					names = append(names, strings.TrimSuffix(marker.qualified, "."+marker.short))
				}
			}
		}
		if len(names) == 0 { // the package of the annotated class
			names = []string{strings.TrimSuffix(c.qualified, "."+c.short)}
		}
		for _, name := range names {
			expression := strings.NewReplacer(`\*\*`, `.*`, `\*`, `[^.]*`).Replace(regexp.QuoteMeta(name))
			if re, err := regexp.Compile(`^` + expression + `\.`); err == nil {
				a.scanned = append(a.scanned, re)
			}
		}
	}
}

// mapperInterface reports an interface that a mapper framework implements.
func (a *analysis) mapperInterface(c *class) bool {
	return a.namespaces[c.qualified] ||
		slices.ContainsFunc(a.scanned, func(re *regexp.Regexp) bool { return re.MatchString(c.qualified) })
}
