package spring

import (
	"path"
	"regexp"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

var (
	gradleArtifact = regexp.MustCompile(`org\.springframework[\w.-]*['":]+\s*(?:name\s*[:=]\s*['"])?([\w-]+)`)
	gradleCatalog  = regexp.MustCompile(`libs\.((?:[\w]+\.)*spring[\w.]*)`)
	gradleVersions = []*regexp.Regexp{
		regexp.MustCompile(`org\.springframework\.boot['"]\)?\s*\)?\s*version\s*\(?\s*['"]([0-9][\w.-]*)['"]`),
		regexp.MustCompile(`spring-boot-(?:dependencies|gradle-plugin):([0-9][\w.-]*)`),
		regexp.MustCompile(`(?im)^\s*(?:ext\.|set\()?['"]?spring[-_.]?boot[-_.]?version['"]?\s*[=:,]\s*['"]?([0-9][\w.-]*)`),
	}
	gradleProject  = regexp.MustCompile(`(?m)^\s*(?:implementation|api|compile|runtimeOnly|compileOnly)\s*\(?\s*project\(\s*['":]+([\w:.-]+)`)
	catalogVersion = regexp.MustCompile(`(?im)^\s*spring[-_.]?boot(?:[-_.]?version)?\s*=\s*"([0-9][\w.-]*)"`)
)

func (m *module) readGradle(idx *reader.Index, file string) {
	text, ok := idx.TextFile(file)
	if !ok {
		return
	}
	var web, flux bool
	for _, match := range gradleProject.FindAllStringSubmatch(text, -1) {
		m.dependencies = append(m.dependencies, strings.ReplaceAll(match[1], ":", "/"))
	}
	for i, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			continue
		}
		for _, match := range gradleArtifact.FindAllStringSubmatch(line, -1) {
			m.dependency(idx, file, match[1], i+1, &web, &flux)
		}
		for _, match := range gradleCatalog.FindAllStringSubmatch(line, -1) {
			m.dependency(idx, file, strings.ReplaceAll(match[1], ".", "-"), i+1, &web, &flux)
		}
		if !m.spring && strings.Contains(line, "org.springframework") {
			m.spring, m.evidence = true, idx.RefLines(file, i+1, i+1, "")
		}
	}
	m.webflux = flux && !web
	if m.version == "" {
		m.version = gradleVersion(idx, m.dir)
	}
}

// gradleVersion searches the build files of a folder and of those above it.
func gradleVersion(idx *reader.Index, dir string) string {
	for {
		for _, name := range []string{"build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts", "gradle.properties"} {
			text, ok := idx.TextFile(path.Join(dir, name))
			if !ok {
				continue
			}
			for _, re := range gradleVersions {
				if match := re.FindStringSubmatch(text); match != nil {
					return match[1]
				}
			}
		}
		if text, ok := idx.TextFile(path.Join(dir, "gradle", "libs.versions.toml")); ok {
			if match := catalogVersion.FindStringSubmatch(text); match != nil {
				return match[1]
			}
		}
		if dir == "" {
			return ""
		}
		dir = dirOf(dir)
	}
}
