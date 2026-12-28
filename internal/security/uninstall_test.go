package security_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// deletions returns the patterns of the files the uninstaller deletes, with
// "/" and with "*" for the folder of each project or investigation.
func deletions(t *testing.T) []string {
	t.Helper()
	script, err := os.ReadFile(filepath.Join("..", "..", "desktop", "build", "installer", "apiwitness.nsi"))
	if err != nil {
		t.Fatal(err)
	}
	_, function, found := strings.Cut(string(script), "Function un.DeleteData")
	if !found {
		t.Fatal("the script has no un.DeleteData")
	}
	function, _, _ = strings.Cut(function, "FunctionEnd")
	var out []string
	for _, match := range regexp.MustCompile(`(?m)^\s*Delete "([^"]+)"`).FindAllStringSubmatch(function, -1) {
		out = append(out, strings.ReplaceAll(strings.ReplaceAll(match[1], `\`, "/"), "$1", "*"))
	}
	return out
}

func deleted(patterns []string, file string) bool {
	for _, pattern := range patterns {
		if ok, _ := path.Match(pattern, file); ok {
			return true
		}
	}
	return false
}

// constant returns the value of a string constant declared in a source file.
func constant(t *testing.T, file, name string) string {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), filepath.Join("..", filepath.FromSlash(file)), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	value := ""
	ast.Inspect(parsed, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, ident := range spec.Names {
			if ident.Name != name || i >= len(spec.Values) {
				continue
			}
			if literal, ok := spec.Values[i].(*ast.BasicLit); ok {
				value, _ = strconv.Unquote(literal.Value)
			}
		}
		return true
	})
	if value == "" {
		t.Fatalf("%s declares no constant %s", file, name)
	}
	return value
}

func TestTheUninstallerKnowsEveryNameInTheCode(t *testing.T) {
	const roaming, local = "$APPDATA/ApiWitness/", "$LOCALAPPDATA/ApiWitness/"
	config := roaming + constant(t, "config/paths.go", "configName")
	database := local + "projects/p/" + constant(t, "config/paths.go", "databaseName")
	control := local + "investigations/run-1/control/"
	files := []string{
		config,
		config + ".lock",
		config + ".lock" + constant(t, "config/update.go", "gateSuffix"),
		config + ".123.tmp",
		database, database + "-wal", database + "-shm", database + "-journal",
		database + ".v1-2-3.bak", database + ".v1-2-3.bak-journal",
		local + constant(t, "app/core/investigate.go", "investigationLock"),
		local + "doctor-123.tmp",
		control + app.SessionFile, control + app.ModelFile, control + app.ResultsFile,
		control + "mcp.json",
	}
	patterns := deletions(t)
	for _, file := range files {
		if !deleted(patterns, file) {
			t.Errorf("the uninstaller does not delete %s", file)
		}
	}
}

// A file the product starts to write, and nobody added to the list, shows here.
func TestTheUninstallerDeletesWhatTheProductWrote(t *testing.T) {
	ctx := context.Background()
	service, paths := newService(t)
	id := analyze(t, service, project(t, "uninstall", nil))
	if _, err := service.SaveEnvironment(ctx, app.SaveEnvironmentRequest{ProjectID: id,
		Environment: app.EnvironmentView{Name: "local", BaseURL: "http://127.0.0.1:1"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AcceptConsent(ctx, app.ConsentRequest{ProjectID: id, Agent: "claude"}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Doctor(ctx, app.ProjectRequest{ProjectID: id}); err != nil {
		t.Fatal(err)
	}
	patterns := deletions(t)
	// The database is open, so its log files are there too.
	written := 0
	for file := range filesUnder(t, filepath.Dir(paths.ConfigFile)) {
		var installed string
		if below, err := filepath.Rel(paths.DataDir, file); err == nil && filepath.IsLocal(below) {
			installed = "$LOCALAPPDATA/ApiWitness/" + filepath.ToSlash(below)
		} else if below, err := filepath.Rel(paths.UserRoot, file); err == nil && filepath.IsLocal(below) {
			continue // scenarios and exports are kept
		} else {
			installed = "$APPDATA/ApiWitness/" + filepath.Base(file)
		}
		written++
		if !deleted(patterns, installed) {
			t.Errorf("the uninstaller does not delete %s", installed)
		}
	}
	if written < 3 {
		t.Fatalf("only %d files were written", written)
	}
}
