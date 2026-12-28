package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadMissingAndBlankGiveDefaults(t *testing.T) {
	for _, path := range []string{filepath.Join(t.TempDir(), "none.yaml"), writeConfig(t, "\n")} {
		got, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, Default()) {
			t.Errorf("Load = %+v, want defaults", got)
		}
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	got, err := Load(writeConfig(t, "version: 1\nhistory:\n  runs: 10\nagents:\n  timeout: 90s\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got.History != (History{Runs: 10, Days: 30}) || got.Agents.Timeout != 90*time.Second {
		t.Errorf("Load = %+v", got)
	}
}

func TestLoadRejects(t *testing.T) {
	const environment = `version: 1
projects:
  orders:
    name: Orders
    root: C:\orders
    environments:
      local:
        base_url: http://localhost
`
	tests := []struct{ name, content, want string }{
		{"unknown key", "version: 1\nhistroy: {}\n", "[2:1] unknown field \"histroy\""},
		{"unknown nested key", environment + "        tokn: env:A\n", "[9:9] unknown field \"tokn\""},
		{"literal secret", environment + "        auth: { type: bearer, token: s3cr3t }\n", "not a literal secret"},
		{"syntax error beside a secret", environment + "        auth: { type: bearer, token: s3cr3t\n", "[9:"},
		{"wrong type beside a secret", environment + "        auth: s3cr3t\n", "[9:"},
		{"missing version", "history: {}\n", "version must be 1"},
		{"newer version", "version: 2\n", "version must be 1"},
		{"second document", "version: 1\n---\nversion: 1\n", "only one YAML document"},
		{"bad duration", "version: 1\nagents:\n  timeout: soon\n", "duration"},
		{"negative limit", "version: 1\nhistory:\n  days: -1\n", "negative"},
		{"unsafe id", "version: 1\nprojects:\n  a/b: {name: a, root: b}\n", "project id"},
		{"ids differing by case", "version: 1\nprojects:\n  api: {name: a, root: b}\n  API: {name: a, root: b}\n", "project id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeConfig(t, tt.content))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.want)
			}
			if strings.Contains(err.Error(), "s3cr3t") {
				t.Fatalf("error repeats the secret: %v", err)
			}
		})
	}
}

func TestSaveThenLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "config.yaml")
	want := Default()
	want.Agents.Timeout = 90 * time.Second
	want.Projects = map[string]Project{"orders": {
		Name: "Orders: API", Root: `C:\src\orders`, ScenariosDir: `C:\s`, ExportsDir: `C:\e`,
		Exclude: []string{"**/build/**"},
		Environments: map[string]Environment{"local": {
			BaseURL: "http://localhost:8080", AllowUnattended: true, FollowRedirects: true,
			AllowNonLoopback: true, Auth: Auth{Type: AuthBearer, Token: "env:TOKEN"},
		}},
	}}
	// Saving twice proves that an existing file is replaced.
	for range 2 {
		if err := Save(path, want); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load = %+v, want %+v", got, want)
	}
}

func TestSaveRefusedLeavesFileUntouched(t *testing.T) {
	path := writeConfig(t, "version: 1\n")
	cfg := Default()
	cfg.Projects = map[string]Project{"a": {Environments: map[string]Environment{
		"local": {BaseURL: "http://localhost", Auth: Auth{Type: AuthBearer, Token: "s3cr3t"}},
	}}}

	err := Save(path, cfg)
	if err == nil || strings.Contains(err.Error(), "s3cr3t") {
		t.Fatalf("Save error = %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "version: 1\n" {
		t.Errorf("file changed to %q", data)
	}
}
