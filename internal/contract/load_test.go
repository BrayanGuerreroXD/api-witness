package contract

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
)

// write creates files under a temporary folder and returns it.
func write(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func ids(c *Contract) []string {
	var out []string
	for _, f := range c.Facts {
		out = append(out, f.ID)
	}
	return out
}

const header = "openapi: 3.1.0\ninfo: {title: t, version: '1'}\n"

func TestAC_OA_4_UnsupportedFilesGiveClearErrors(t *testing.T) {
	aliases := header + "x-a: &a [1,1,1,1,1,1,1,1,1,1]\n"
	for i, name := 0, "a"; i < 8; i++ {
		next := string(rune('b' + i))
		aliases += "x-" + next + ": &" + next + " [" + strings.Repeat("*"+name+",", 10) + "1]\n"
		name = next
	}
	tests := []struct {
		name, content string
		want          error
	}{
		{"swagger", "swagger: '2.0'\npaths: {}\n", ErrSwagger},
		{"swagger in json", `{"swagger":"2.0"}`, ErrSwagger},
		{"not openapi", "name: something\n", ErrVersion},
		{"other version", "openapi: 4.0.0\n", ErrVersion},
		{"a list", "- a\n- b\n", ErrVersion},
		{"empty", "", ErrVersion},
		{"broken yaml", "openapi: [", ErrInvalid},
		{"broken json", `{"openapi":`, ErrInvalid},
		{"wrong shape", header + "paths: 3\n", ErrInvalid},
		{"missing target", header + "paths: {/a: {get: {responses: {'200': {$ref: '#/components/responses/No'}}}}}\n", ErrInvalid},
		{"too large", header + "x: " + strings.Repeat("a", maxFileSize), ErrTooLarge},
		{"alias bomb", aliases, nil},
		{"deep flow", header + "x: " + strings.Repeat("[", 200_000) + strings.Repeat("]", 200_000), ErrInvalid},
		{"deep nesting", header + "x: " + strings.Repeat("[", maxDepth+5) + strings.Repeat("]", maxDepth+5), ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := write(t, map[string]string{"api.yaml": tt.content})
			c, err := LoadFile(context.Background(), filepath.Join(dir, "api.yaml"))
			if err == nil || c != nil {
				t.Fatalf("got %v, %v; want an error", c, err)
			}
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if entries, _ := os.ReadDir(dir); len(entries) != 1 {
				t.Error("the folder changed")
			}
		})
	}
}

func TestReferenceCyclesEnd(t *testing.T) {
	tests := []struct{ name, schemas string }{
		{"object", "A: {type: object, properties: {next: {$ref: '#/components/schemas/A'}}}"},
		{"two objects", "A: {type: object, properties: {b: {$ref: '#/components/schemas/B'}}}\n" +
			"    B: {type: object, properties: {a: {$ref: '#/components/schemas/A'}}}"},
		{"array of itself", "A: {type: array, items: {$ref: '#/components/schemas/A'}}"},
		{"allOf itself", "A: {allOf: [{$ref: '#/components/schemas/A'}, {type: object, properties: {a: {type: string}}}]}"},
		{"only references", "A: {$ref: '#/components/schemas/B'}\n    B: {$ref: '#/components/schemas/A'}"},
		{"itself", "A: {$ref: '#/components/schemas/A'}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := write(t, map[string]string{"api.yaml": header +
				"paths:\n  /a:\n    get:\n      responses:\n        '200':\n          description: d\n" +
				"          content: {application/json: {schema: {$ref: '#/components/schemas/A'}}}\n" +
				"components:\n  schemas:\n    " + tt.schemas + "\n"})
			c, err := LoadFile(context.Background(), filepath.Join(dir, "api.yaml"))
			if err != nil {
				if !errors.Is(err, ErrInvalid) {
					t.Fatal(err)
				}
				return
			}
			Compare(c.Facts, c.Facts, nil)
		})
	}
}

func TestRemoteAndOutsideReferencesAreReportedNotFollowed(t *testing.T) {
	dir := write(t, map[string]string{
		"secret.yaml":    "type: object\nproperties: {password: {type: string}}\n",
		"api/inner.yaml": "type: object\nproperties: {name: {type: string}}\n",
		"api/openapi.yaml": header + `paths:
  /a:
    post:
      parameters:
        - {$ref: 'http://169.254.169.254/latest'}
      requestBody:
        content: {application/json: {schema: {$ref: '../secret.yaml'}}}
      responses:
        '200':
          description: d
          content: {application/json: {schema: {$ref: './inner.yaml'}}}
        '404': {$ref: '//example.com/x.yaml#/a'}
        '409': {$ref: 'file:///etc/passwd'}
        '401': {$ref: '/etc/passwd'}
        '403': {$ref: '..%2Fsecret.yaml'}
`,
	})
	c, err := LoadFile(context.Background(), filepath.Join(dir, "api", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Notes) != 6 {
		t.Errorf("notes = %d: %v", len(c.Notes), c.Notes)
	}
	got := ids(c)
	if !slices.Contains(got, "schema_field:inner.name"+idSuffix) {
		t.Errorf("the file inside the folder was not read: %v", got)
	}
	for _, id := range got {
		if strings.Contains(id, "password") {
			t.Errorf("a file outside the folder was read: %s", id)
		}
	}

	// Inside the project the same reference is allowed.
	root, err := project.NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	c, err = LoadProject(context.Background(), root, "api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(ids(c), "schema_field:secret.password"+idSuffix) {
		t.Errorf("a reference inside the project was not followed: %v", ids(c))
	}
	if _, err := LoadProject(context.Background(), root, "../api.yaml"); !errors.Is(err, project.ErrInvalidPath) {
		t.Errorf("error = %v, want an invalid path", err)
	}
}

func TestStatementsAndEvidence(t *testing.T) {
	dir := write(t, map[string]string{"api.json": `{
  "openapi": "3.1.0", "info": {"title": "t", "version": "1"},
  "security": [{"token": []}],
  "components": {"securitySchemes": {"token": {"type": "http", "scheme": "Bearer"}}},
  "paths": {"/a/b": {"get": {
    "parameters": [{"name": "q", "in": "query", "schema": {"type": ["string", "null"], "pattern": "x+"}}],
    "responses": {"200": {"description": "d", "content": {"application/json": {"schema":
      {"type": "object", "additionalProperties": {"type": "integer", "exclusiveMinimum": 0}}}}},
      "418": {"description": "d"}, "default": {"description": "d"}}
  }}}
}`})
	c, err := LoadFile(context.Background(), filepath.Join(dir, "api.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"operation:GET /a/b", "parameter:GET /a/b:query.q", "constraint:GET /a/b:query.q:pattern",
		"outcome:GET /a/b:success:200", "response_schema:GET /a/b:success", "auth:GET /a/b:bearer",
	}
	got := ids(c)
	for i := range want {
		want[i] += idSuffix
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("facts = %q, want %q", got, want)
	}
	for _, f := range c.Facts {
		ref := f.Evidence[0].Contract
		if ref.Path != "api.json" || !strings.HasPrefix(ref.Pointer, "/") || !strings.HasPrefix(ref.Hash, "sha256:") {
			t.Errorf("%s: evidence %+v", f.ID, ref)
		}
		if f.Kind == knowledge.KindParameter && (ref.Pointer != "/paths/~1a~1b/get/parameters/0" || f.Value.Type != "string") {
			t.Errorf("parameter: %s, %s", ref.Pointer, f.Value.Type)
		}
	}
}

func TestServerBasePaths(t *testing.T) {
	tests := []struct {
		name, servers, path string
		notes               int
	}{
		{"none", "", "/a", 0},
		{"full url", "[{url: 'https://example.com/api/v1/'}]", "/api/v1/a", 0},
		{"plain path", "[{url: /api}]", "/api/a", 0},
		{"host variable", "[{url: '{server}/api'}]", "/api/a", 0},
		{"one path twice", "[{url: 'http://a/api'}, {url: 'http://b/api'}]", "/api/a", 0},
		{"ambiguous", "[{url: /v1}, {url: /v2}]", "/a", 1},
		{"path variable", "[{url: '/api/{version}'}]", "/a", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := header + "paths: {/a: {get: {responses: {}}}}\n"
			if tt.servers != "" {
				content += "servers: " + tt.servers + "\n"
			}
			dir := write(t, map[string]string{"api.yaml": content})
			c, err := LoadFile(context.Background(), filepath.Join(dir, "api.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if got := c.Facts[0].Value.Path; got != tt.path || len(c.Notes) != tt.notes {
				t.Errorf("path %q, notes %v", got, c.Notes)
			}
		})
	}
}

func TestLoadingStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := LoadFile(ctx, testdata("openapi", "matching.yaml")); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v", err)
	}
}
