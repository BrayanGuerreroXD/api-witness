package express

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

var testPath = regexp.MustCompile(`(^|/)(tests?|__tests__|__mocks__|e2e|cypress)/|[.\-](test|spec|e2e|e2e-spec)\.[cm]?[jt]sx?$|\.d\.[cm]?ts$`)

var majorVersion = regexp.MustCompile(`^[\s^~>=v]*(\d+)(\.[0-9x*]+)*`)

// manifest is what a package.json says about its module.
type manifest struct {
	dir     string // "" for the root
	express string // declared version, "" when absent
	nest    bool
	line    int
}

func dirOf(p string) string {
	if d := path.Dir(p); d != "." {
		return d
	}
	return ""
}

func within(dir, file string) bool { return dir == "" || strings.HasPrefix(file, dir+"/") }

func manifests(idx *reader.Index) []manifest {
	var out []manifest
	for _, p := range idx.Files() {
		if path.Base(p) != "package.json" || testPath.MatchString(p) {
			continue
		}
		text, ok := idx.TextFile(p)
		if !ok {
			continue
		}
		var data struct {
			Dependencies     map[string]string `json:"dependencies"`
			PeerDependencies map[string]string `json:"peerDependencies"`
		}
		if json.Unmarshal([]byte(text), &data) != nil {
			continue
		}
		m := manifest{dir: dirOf(p), express: data.Dependencies["express"], nest: data.Dependencies["@nestjs/core"] != ""}
		if m.express == "" {
			m.express = data.PeerDependencies["express"]
		}
		for i, line := range strings.Split(text, "\n") {
			if strings.Contains(line, `"express"`) {
				m.line = i + 1
				break
			}
		}
		out = append(out, m)
	}
	return out
}

// owner returns the manifest with the longest folder that holds a file.
func owner(all []manifest, file string) *manifest {
	var best *manifest
	for i := range all {
		if within(all[i].dir, file) && (best == nil || len(all[i].dir) > len(best.dir)) {
			best = &all[i]
		}
	}
	return best
}

var expressImport = regexp.MustCompile(`(from\s+|require\(\s*)['"]express['"]`)

// Detect returns one entry for each module that declares Express 4 or 5, or
// imports it without a manifest that says which. A module that NestJS owns is
// left to its own pack.
func (Pack) Detect(ctx context.Context, idx *reader.Index) ([]knowledge.Framework, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("detect express: %w", err)
	}
	all := manifests(idx)
	var out []knowledge.Framework
	for _, m := range all {
		match := majorVersion.FindStringSubmatch(m.express)
		if m.express == "" || m.nest {
			continue
		}
		version := ""
		if match != nil {
			major, err := strconv.Atoi(match[1])
			if err != nil || major < 4 || major > 5 {
				continue
			}
			version = strings.TrimLeft(match[0], " \t^~>=v")
		}
		file := path.Join(m.dir, "package.json")
		out = append(out, knowledge.Framework{Name: "express", Version: version, Module: m.dir,
			Evidence: idx.RefLines(file, max(1, m.line), max(1, m.line), "")})
	}
	if len(out) > 0 {
		return out, nil
	}
	for _, p := range idx.Files() {
		f, ok := idx.File(p)
		if !ok || f.Language == "" || testPath.MatchString(p) {
			continue
		}
		if m := owner(all, p); m != nil && (m.nest || m.express != "") {
			continue
		}
		if text, _ := idx.TextFile(p); expressImport.MatchString(text) {
			return []knowledge.Framework{{Name: "express", Evidence: idx.RefLines(p, 1, 1, "")}}, nil
		}
	}
	return nil, nil
}

// matches reports whether a detected version lies in the range of a rule.
func matches(versionRange, version string) (bool, error) {
	ok, err := packs.MatchVersion(versionRange, version)
	if err != nil {
		return false, fmt.Errorf("match express version: %w", err)
	}
	return ok, nil
}
