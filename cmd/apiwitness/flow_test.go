package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/testapi"
)

const token = "e2e-token-value-1234"

var (
	fixtureDir   = filepath.Join("..", "..", "testdata", "spring", "users-mvc")
	scenariosDir = filepath.Join("..", "..", "testdata", "scenarios", "users-mvc")
)

// result is what one command line did.
type result struct {
	code           int
	stdout, stderr string
}

// command runs one command line in a folder.
type command func(t *testing.T, dir string, args ...string) result

// copyFiles copies a folder into a new one.
func copyFiles(t *testing.T, from, to string) string {
	t.Helper()
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		t.Fatal(err)
	}
	return to
}

// snapshot describes every entry of a folder with its content and time.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Lstat, because Windows updates the times of a listing late.
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		out[path] = info.ModTime().String()
		if !entry.IsDir() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			out[path] += fmt.Sprintf(" %x", sha256.Sum256(data))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// noSecret fails when a file under root holds the token.
func noSecret(t *testing.T, root string) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(data), token) {
			t.Errorf("AC-RN-3: the token is in %s", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// session is one user: a command runner, a copy of the sources and an API.
type session struct {
	t       *testing.T
	command command
	project string
}

// ok runs a command that must end with code, and returns what it printed.
func (s session) ok(code int, args ...string) result {
	s.t.Helper()
	got := s.command(s.t, s.project, args...)
	if got.code != code {
		s.t.Fatalf("%v: exit %d, want %d\n%s\n%s", args, got.code, code, got.stdout, got.stderr)
	}
	return got
}

func api(t *testing.T, options testapi.Options) string {
	t.Helper()
	options.Token = token
	server := httptest.NewServer(testapi.New(options))
	t.Cleanup(server.Close)
	return server.URL
}

// flowCase is one framework's project that the flow runs on. Both behave as
// the same API, apart from the status of invalid input.
type flowCase struct {
	fixture, scenarios string
	source             string          // a file the citations of creation name
	api, wrong         testapi.Options // the API as the project, and one that is not
}

var springCase = flowCase{
	fixture: fixtureDir, scenarios: scenariosDir, source: "UserController.java:",
	wrong: testapi.Options{WrongValidationStatus: true},
}

var fastapiCase = flowCase{
	fixture:   filepath.Join("..", "..", "testdata", "fastapi", "users-api"),
	scenarios: filepath.Join("..", "..", "testdata", "scenarios", "fastapi-users"),
	source:    "users.py:",
	api:       testapi.Options{InvalidInputStatus: 422},
}

// fullFlow is the path a user takes: analyse, read, validate, run, export and
// diagnose. home is the APIWITNESS_HOME the commands use.
func fullFlow(t *testing.T, run command, home string, c flowCase) {
	t.Helper()
	work := t.TempDir()
	s := session{t: t, command: run, project: copyFiles(t, c.fixture, filepath.Join(work, "project"))}
	scenarios := copyFiles(t, c.scenarios, filepath.Join(work, "scenarios"))
	before := snapshot(t, s.project)

	s.ok(0, "analyze", ".")
	again := s.ok(0, "analyze", ".")
	if !strings.Contains(again.stderr, "nothing changed") || strings.Contains(again.stderr, "reading ") {
		t.Errorf("AC-RD-6: the second analysis read files:\n%s", again.stderr)
	}
	var operations struct {
		Data struct {
			Total int `json:"total"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(s.ok(0, "ops", "--json").stdout), &operations); err != nil || operations.Data.Total != 5 {
		t.Errorf("operations: %+v %v", operations, err)
	}
	show := s.ok(0, "show", "POST /api/users").stdout
	if !strings.Contains(show, c.source) || strings.Contains(show, "confirmed") {
		t.Errorf("show before any run:\n%s", show)
	}

	s.ok(0, "config", "set", "scenarios-dir", scenarios)
	s.ok(0, "env", "add", "local", "--url", api(t, c.api), "--token", "env:API_TOKEN", "--allow-unattended")
	names := []string{"blank-name", "create-and-fetch", "duplicate-email", "unknown-id"}
	for _, name := range names {
		s.ok(0, "scenario", "validate", name)
		s.ok(0, "run", name, "--env", "local", "--yes")
	}
	// AC-SC-7: the API requires unique emails, so a second run must differ.
	s.ok(0, "run", "create-and-fetch", "--env", "local", "--yes")
	// A new scenario written from the facts runs as it is.
	s.ok(0, "scenario", "new", "Fresh user", "--op", "POST /api/users",
		"--op", "GET /api/users/{id}", "--op", "DELETE /api/users/{id}")
	s.ok(0, "run", "fresh-user", "--env", "local", "--yes")

	if show := s.ok(0, "show", "POST /api/users").stdout; !strings.Contains(show, "confirmed on local ") {
		t.Errorf("AC-RN-4: no confirmed outcome:\n%s", show)
	}
	s.ok(0, "env", "add", "wrong", "--url", api(t, c.wrong),
		"--token", "env:API_TOKEN", "--allow-unattended")
	s.ok(1, "run", "blank-name", "--env", "wrong", "--yes")
	if show := s.ok(0, "show", "POST /api/users").stdout; !strings.Contains(show, "contradicted on wrong ") ||
		!strings.Contains(show, "confirmed on local ") {
		t.Errorf("AC-RN-4: an environment is missing:\n%s", show)
	}

	out := filepath.Join(work, "out", "users.postman_collection.json")
	s.ok(0, "export", "postman", "create-and-fetch", "--env", "local", "--out", out)
	for _, file := range []string{out, filepath.Join(work, "out", "users.postman_environment.json")} {
		if data, err := os.ReadFile(file); err != nil || !json.Valid(data) {
			t.Errorf("export %s: %v", file, err)
		}
	}
	s.ok(0, "doctor")

	noSecret(t, home)
	noSecret(t, work)
	if after := snapshot(t, s.project); !maps.Equal(before, after) {
		t.Errorf("AC-AR-3: the sources changed:\nbefore %v\nafter  %v", before, after)
	}
}
