package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/app/core"
	"github.com/BrayanGuerreroXD/api-witness/internal/cli"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/testapi"
)

// agentPath names the variable that holds the only folder the built program
// may search for an agent. Unset, it finds none: it is not a test binary, so
// nothing else keeps it away from the agents of the machine.
const agentPath = "APIWITNESS_TEST_PATH"

// compiled runs the built program with its data under home.
func compiled(binary, home string) command {
	return func(t *testing.T, dir string, args ...string) result {
		t.Helper()
		var out, errOut bytes.Buffer
		cmd := exec.CommandContext(t.Context(), binary, args...)
		cmd.Dir, cmd.Stdout, cmd.Stderr = dir, &out, &errOut
		path := os.Getenv(agentPath)
		if path == "" {
			path = t.TempDir()
		}
		cmd.Env = append(slices.DeleteFunc(os.Environ(), func(v string) bool {
			name, _, _ := strings.Cut(v, "=")
			return strings.HasPrefix(name, "APIWITNESS_") || strings.EqualFold(name, "PATH")
		}), "PATH="+path, config.HomeEnv+"="+home, "API_TOKEN="+token)
		err := cmd.Run()
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			t.Fatal(err)
		}
		return result{cmd.ProcessState.ExitCode(), out.String(), errOut.String()}
	}
}

func TestAC_CL_1_FullFlowWithTheCompiledBinary(t *testing.T) {
	binary, home := build(t), t.TempDir()
	fullFlow(t, compiled(binary, home), home, springCase)
}

// guard refuses every connection that leaves the machine.
type guard struct {
	mu      sync.Mutex
	refused []string
}

func (g *guard) dial(ctx context.Context, network, address string) (net.Conn, error) {
	target, err := netip.ParseAddrPort(address)
	if err != nil || !target.Addr().IsLoopback() {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.refused = append(g.refused, address)
		return nil, errors.New("outbound connections are blocked")
	}
	return (&net.Dialer{}).DialContext(ctx, network, address)
}

// guarded runs the command tree in this process, with a dialer that only
// reaches this machine.
func guarded(g *guard, paths config.Paths) command {
	return func(t *testing.T, dir string, args ...string) result {
		t.Helper()
		getenv := func(name string) string {
			if name == "API_TOKEN" {
				return token
			}
			return ""
		}
		var out, errOut bytes.Buffer
		code := cli.Run(t.Context(), cli.Options{
			Open: func(o cli.OpenOptions) (app.Service, func() error, error) {
				s, err := core.New(core.Options{
					Paths: paths, ScenariosDirFlag: o.ScenariosDir, Getenv: getenv, Dial: g.dial,
					Lookup: func(context.Context, string) ([]netip.Addr, error) {
						return []netip.Addr{netip.MustParseAddr("203.0.113.7")}, nil
					},
				})
				if err != nil {
					return nil, nil, err
				}
				return s, s.Close, nil
			},
			Out: &out, Err: &errOut, Getenv: getenv, Dir: dir,
		}, args)
		return result{code, out.String(), errOut.String()}
	}
}

func TestAC_SE_2_FullFlowWithOnlyLoopbackConnections(t *testing.T) {
	home := t.TempDir()
	t.Setenv(config.HomeEnv, home)
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	g := &guard{}
	run := guarded(g, paths)
	fullFlow(t, run, home, springCase)
	if len(g.refused) != 0 {
		t.Errorf("the flow tried to reach %v", g.refused)
	}

	// The guard is in the path of a run: a remote target is refused by it.
	work := t.TempDir()
	s := session{t: t, command: run, project: copyFiles(t, fixtureDir, filepath.Join(work, "users-mvc"))}
	s.ok(0, "analyze", ".")
	s.ok(0, "env", "add", "remote", "--url", "http://api.example.test", "--allow-non-loopback", "--allow-unattended")
	s.ok(cli.ExitUnreachable, "--scenarios-dir", copyFiles(t, scenariosDir, filepath.Join(work, "s")),
		"run", "unknown-id", "--env", "remote", "--yes")
	if len(g.refused) == 0 {
		t.Error("the run did not go through the guard")
	}
}

// AC-SC-9: a colleague has the scenario file and a matching API, but not the
// sources. The run is confirmed on a terminal, so it is driven in this process.
func TestAC_SC_9_AScenarioFileRunsWithoutTheSources(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	t.Setenv(config.HomeEnv, home)
	t.Setenv("API_TOKEN", token)
	file := filepath.Join(copyFiles(t, scenariosDir, filepath.Join(work, "received")), "create-and-fetch.scenario.yaml")
	args := []string{"run", "--file", file, "--url", api(t, testapi.Options{}), "--token", "env:API_TOKEN"}

	var out, errOut bytes.Buffer
	code := cli.Run(t.Context(), cli.Options{
		Open: open, In: strings.NewReader("y\n"), Out: &out, Err: &errOut,
		Interactive: true, Getenv: os.Getenv, Dir: work,
	}, args)
	if code != cli.ExitOK || !strings.Contains(out.String(), "Note: citations cannot be checked") {
		t.Fatalf("exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		t.Errorf("the run wrote %v %v", entries, err)
	}

	// Without a person nothing is sent, whatever the flags say.
	s := session{t: t, command: compiled(build(t), home), project: work}
	s.ok(cli.ExitBlocked, args...)
	s.ok(cli.ExitBlocked, append(args, "--yes")...)
}

func TestAC_KM_7_FullFlowOfAFastAPIProjectWithTheCompiledBinary(t *testing.T) {
	binary, home := build(t), t.TempDir()
	fullFlow(t, compiled(binary, home), home, fastapiCase)
}
