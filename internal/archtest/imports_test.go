// Package archtest enforces the module boundaries AR-1 to AR-4.
package archtest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// modulePath is the path go.mod gives this module.
var modulePath = func() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	return info.Main.Path
}()

// surfaces maps each surface to the module packages it may import besides
// internal/app and internal/version (AR-1). internal/cli is the command tree
// of cmd/, so it follows the same rule.
var surfaces = map[string][]string{
	"cmd":                {"internal/cli", "internal/mcpserver"},
	"internal/cli":       {"internal/mcpserver"},
	"internal/mcpserver": nil,
	"desktop/services":   nil,
}

// frameworkName matches identifiers that would tie a model to one framework.
// "Express" counts only as a whole word, so that "Expression" is allowed.
var frameworkName = regexp.MustCompile(`(?i:spring|webflux|fastapi|nestjs)|Express([A-Z_]|$)|^express$`)

// neutralModels are the packages whose declared names must stay neutral.
var neutralModels = []string{"internal/knowledge", "internal/scenario", "internal/runner", "internal/app"}

// within reports whether pkg is dir or lies under it.
func within(pkg, dir string) bool { return pkg == dir || strings.HasPrefix(pkg, dir+"/") }

// mayImport reports whether an allowed package covers target. The desktop
// services get the listed packages only, never the application core below them:
// desktop/main.go builds it and hands it to them.
func mayImport(surface, target, allowed string) bool {
	if surface == "desktop/services" {
		return target == allowed
	}
	return within(target, allowed)
}

// forbidden returns why the package at dir may not import path, or "".
func forbidden(dir, path string) string {
	target, internal := strings.CutPrefix(path, modulePath+"/")
	if within(dir, "internal/knowledge") {
		first, _, _ := strings.Cut(path, "/")
		if internal && within(target, "internal/knowledge") {
			return ""
		}
		if strings.Contains(first, ".") || first == "database" {
			return "AR-3: knowledge imports only the standard library, without storage"
		}
	}
	if !internal {
		return ""
	}
	if within(dir, "internal") && (within(target, "cmd") || within(target, "desktop")) {
		return "AR-2: internal/ never imports from cmd/ or desktop/"
	}
	for surface, extra := range surfaces {
		if !within(dir, surface) || within(target, surface) {
			continue
		}
		allowed := append([]string{"internal/app", "internal/version"}, extra...)
		if !slices.ContainsFunc(allowed, func(a string) bool { return mayImport(surface, target, a) }) {
			return "AR-1: surfaces reach the product only through internal/app"
		}
	}
	if strings.HasPrefix(target, "internal/packs/") &&
		!within(dir, "internal/packs") && !within(dir, "internal/app/core") {
		return "AR-4: framework packs are used only by packs and the application core"
	}
	return ""
}

// check parses every non-test Go file under root and returns the violations.
func check(root string) ([]string, error) {
	var violations []string
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if file != root && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		dir := filepath.ToSlash(filepath.Dir(rel))
		for _, spec := range parsed.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if why := forbidden(dir, path); why != "" {
				violations = append(violations, fmt.Sprintf("%s imports %q (%s)", rel, path, why))
			}
		}
		if slices.ContainsFunc(neutralModels, func(m string) bool { return within(dir, m) }) {
			for _, ident := range declaredNames(parsed) {
				if frameworkName.MatchString(ident) {
					violations = append(violations, fmt.Sprintf("%s declares %q (AR-4: the model stays neutral)", rel, ident))
				}
			}
		}
		return nil
	})
	return violations, err
}

// declaredNames returns the names of the types, fields, functions and values
// declared in a file.
func declaredNames(file *ast.File) []string {
	var names []string
	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.TypeSpec:
			names = append(names, n.Name.Name)
		case *ast.FuncDecl:
			names = append(names, n.Name.Name)
		case *ast.Field:
			for _, ident := range n.Names {
				names = append(names, ident.Name)
			}
		case *ast.ValueSpec:
			for _, ident := range n.Names {
				names = append(names, ident.Name)
			}
		}
		return true
	})
	return names
}

func TestModuleBoundaries(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("find the module root: %v", err)
	}
	violations, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, violation := range violations {
		t.Error(violation)
	}
}

func TestAC_AR_2_ForbiddenImportIsReported(t *testing.T) {
	m := modulePath + "/"
	tests := []struct {
		name, file, path, rule string // rule is empty when allowed
	}{
		{"cli to store", "internal/cli/a.go", m + "internal/store", "AR-1"},
		{"cmd to scenario", "cmd/apiwitness/a.go", m + "internal/scenario", "AR-1"},
		{"mcp to runner", "internal/mcpserver/a.go", m + "internal/runner", "AR-1"},
		{"services to knowledge", "desktop/services/a.go", m + "internal/knowledge", "AR-1"},
		{"services to the core", "desktop/services/a.go", m + "internal/app/core", "AR-1"},
		{"services to app", "desktop/services/a.go", m + "internal/app", ""},
		{"desktop main to core", "desktop/main.go", m + "internal/app/core", ""},
		{"internal to cmd", "internal/runner/a.go", m + "cmd/apiwitness", "AR-2"},
		{"internal to desktop", "internal/app/a.go", m + "desktop/services", "AR-2"},
		{"knowledge to store", "internal/knowledge/a.go", m + "internal/store", "AR-3"},
		{"knowledge to parser", "internal/knowledge/a.go", "github.com/odvcencio/gotreesitter", "AR-3"},
		{"knowledge to sql", "internal/knowledge/a.go", "database/sql", "AR-3"},
		{"runner to a pack", "internal/runner/a.go", m + "internal/packs/spring", "AR-4"},
		{"cli to app", "internal/cli/a.go", m + "internal/app", ""},
		{"cmd to cli", "cmd/apiwitness/a.go", m + "internal/cli", ""},
		{"core to a pack", "internal/app/core/a.go", m + "internal/packs/spring", ""},
		{"knowledge to stdlib", "internal/knowledge/a.go", "encoding/json", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			violations := checkOne(t, tt.file, fmt.Sprintf("package a\n\nimport _ %q\n", tt.path))
			if tt.rule == "" {
				if len(violations) != 0 {
					t.Fatalf("unexpected violations: %v", violations)
				}
				return
			}
			if len(violations) != 1 || !strings.Contains(violations[0], tt.rule) ||
				!strings.Contains(violations[0], tt.path) {
				t.Fatalf("want one %s violation naming %s, got %v", tt.rule, tt.path, violations)
			}
		})
	}
}

func TestAC_AR_2_FrameworkNameInModelIsReported(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		{"SpringFact", 1}, {"FromExpress", 1}, {"TypeExpression", 0}, {"Framework", 0},
	}
	for _, tt := range tests {
		got := checkOne(t, "internal/knowledge/a.go", "package a\n\ntype "+tt.name+" struct{}\n")
		if len(got) != tt.want {
			t.Errorf("%s: want %d violations, got %v", tt.name, tt.want, got)
		}
	}
}

func checkOne(t *testing.T, file, source string) []string {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, filepath.FromSlash(file))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	violations, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	return violations
}
