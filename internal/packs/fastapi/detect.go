package fastapi

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

const framework = "fastapi"

// buildModule is a folder with build files.
type buildModule struct {
	dir               string
	version, pydantic string
	declares, exact   bool
	evidence          knowledge.SourceRef
}

// Detect returns one entry per module that depends on FastAPI. A module whose
// code imports it but whose build files do not say so has no version.
func (*Pack) Detect(ctx context.Context, idx *reader.Index) ([]knowledge.Framework, error) {
	modules, err := buildModules(ctx, idx)
	if err != nil {
		return nil, err
	}
	c := newCode(idx)
	for _, file := range c.files() {
		line, ok := importLine(idx, file)
		if !ok {
			continue
		}
		m := moduleOf(modules, file)
		if m == nil {
			m = &buildModule{dir: ".", evidence: idx.RefLines(file, line, line, "")}
			modules = append(modules, m)
		}
		if !m.declares {
			m.declares, m.evidence = true, idx.RefLines(file, line, line, "")
		}
	}
	var out []knowledge.Framework
	for _, m := range modules {
		if !m.declares {
			continue
		}
		dir := m.dir
		if dir == "." {
			dir = ""
		}
		out = append(out, knowledge.Framework{Name: framework, Version: m.version, Module: dir, Evidence: m.evidence})
	}
	slices.SortFunc(out, func(a, b knowledge.Framework) int { return strings.Compare(a.Module, b.Module) })
	return out, nil
}

// buildModules reads the build files, one module per folder.
func buildModules(ctx context.Context, idx *reader.Index) ([]*buildModule, error) {
	byDir := map[string]*buildModule{}
	var out []*buildModule
	for _, file := range idx.Files() {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("detect fastapi: %w", err)
		}
		if !isManifest(file) || isTestFile(file) {
			continue
		}
		dir := path.Dir(file)
		if base := path.Base(dir); base == "requirements" && strings.HasSuffix(file, ".txt") {
			dir = path.Dir(dir)
		}
		m, ok := byDir[dir]
		if !ok {
			m = &buildModule{dir: dir}
			byDir[dir] = m
			out = append(out, m)
		}
		content, _ := idx.TextFile(file)
		for _, r := range requirements(file, content) {
			switch r.name {
			case framework, framework + "-slim":
				version := lowest(r.spec)
				m.exact = m.exact || exactSpec(r.spec)
				if !m.declares || m.version == "" && version != "" {
					m.declares, m.version = true, version
					m.evidence = idx.RefLines(file, r.line, r.line, "")
				}
			case "pydantic":
				if v := lowest(r.spec); v != "" && m.pydantic == "" {
					m.pydantic = v
				}
			}
		}
	}
	return out, nil
}

// moduleOf returns the nearest module above a file.
func moduleOf(modules []*buildModule, file string) *buildModule {
	var best *buildModule
	for _, m := range modules {
		if (m.dir == "." || strings.HasPrefix(file, m.dir+"/")) && (best == nil || len(m.dir) > len(best.dir)) {
			best = m
		}
	}
	return best
}

// importLine returns the first line of a file that imports FastAPI.
func importLine(idx *reader.Index, file string) (int, bool) {
	f, ok := idx.File(file)
	if !ok {
		return 0, false
	}
	uses := slices.ContainsFunc(f.Imports, func(i reader.Import) bool {
		return i.Module == framework || strings.HasPrefix(i.Module, framework+".")
	})
	if !uses {
		return 0, false
	}
	for _, n := range f.Tree.Root().NamedChildren() {
		if strings.Contains(n.Kind(), "import") && strings.Contains(n.Text(), framework) {
			return n.Range().StartLine, true
		}
	}
	return 1, true
}

// pydanticOne reports a project on Pydantic 1, where an Optional field with no
// default is not required.
func pydanticOne(ctx context.Context, idx *reader.Index) bool {
	modules, err := buildModules(ctx, idx)
	return err == nil && slices.ContainsFunc(modules, func(m *buildModule) bool {
		return m.pydantic == "1" || strings.HasPrefix(m.pydantic, "1.")
	})
}
