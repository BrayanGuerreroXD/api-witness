package main

import (
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"io/fs"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Only the runner may open connections. The address policy lives there, so
// another network client in the binary would go around it (SE-1, AC-SE-2).
func TestAC_SE_2_OnlyTheRunnerImportsANetworkClient(t *testing.T) {
	const format = `{{if not .Standard}}{{.ImportPath}} {{join .Imports " "}}{{end}}`
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", "-f", format, ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	clients := []string{"net/http", "net/smtp", "net/rpc", "crypto/tls"}
	// pflag and x/sys use the address types of net, and open nothing.
	addressTypes := []string{"github.com/spf13/pflag", "golang.org/x/sys/windows", "golang.org/x/sys/unix"}
	const runner = "github.com/brayanguerrero/apiwitness/internal/runner"
	seen := false
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		pkg, imports := fields[0], fields[1:]
		// The MCP SDK links its HTTP transports beside the stdio one. The next
		// test proves that the product reaches none of them.
		if strings.HasPrefix(pkg, sdk) || strings.HasPrefix(pkg, "golang.org/x/oauth2") {
			continue
		}
		if pkg == runner {
			seen = true
			continue
		}
		for _, path := range imports {
			if slices.Contains(clients, path) || path == "net" && !slices.Contains(addressTypes, pkg) {
				t.Errorf("%s imports %s", pkg, path)
			}
		}
	}
	if !seen {
		t.Error("the runner is not part of the binary")
	}
}

const sdk = "github.com/modelcontextprotocol/go-sdk/"

// TestSE_1_TheProductUsesOnlyTheStdioSideOfTheMCPSDK lists what product code may
// name of the SDK. Nothing in the list opens a connection.
func TestSE_1_TheProductUsesOnlyTheStdioSideOfTheMCPSDK(t *testing.T) {
	allowed := []string{
		"AddTool", "CallToolRequest", "CallToolResult", "Content", "Implementation", "IOTransport",
		"MethodHandler", "NewServer", "Request", "Result", "Server", "ServerCapabilities",
		"ServerOptions", "TextContent", "Tool", "ToolAnnotations",
	}
	for _, dir := range []string{".", filepath.Join("..", "..", "internal")} {
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") ||
				strings.Contains(filepath.ToSlash(path), "internal/deps/") {
				return err
			}
			file, err := parser.ParseFile(gotoken.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			for _, spec := range file.Imports {
				imported, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				outside := strings.HasPrefix(imported, sdk) && (imported != sdk+"mcp" || spec.Name != nil)
				if outside || strings.HasPrefix(imported, "golang.org/x/oauth2") {
					t.Errorf("%s imports %s", path, imported)
				}
			}
			ast.Inspect(file, func(node ast.Node) bool {
				if selector, ok := node.(*ast.SelectorExpr); ok {
					if x, ok := selector.X.(*ast.Ident); ok && x.Name == "mcp" && x.Obj == nil &&
						!slices.Contains(allowed, selector.Sel.Name) {
						t.Errorf("%s uses mcp.%s", path, selector.Sel.Name)
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
