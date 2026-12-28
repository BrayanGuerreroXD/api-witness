package mcpserver_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestAC_CL_6_NoToolReadsOutsideTheProject(t *testing.T) {
	f := newFixture(t)
	links := []string{}
	if runtime.GOOS == "windows" {
		// A junction needs no privilege, unlike a symlink.
		out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(f.root, "junction"), f.outside).CombinedOutput()
		if err != nil {
			t.Fatalf("make junction: %v %s", err, out)
		}
		links = append(links, "junction/secret.java", `junction\secret.java`)
	}
	if err := os.Symlink(f.outside, filepath.Join(f.root, "symlink")); err != nil {
		t.Log("symlinks need a privilege here:", err)
	} else {
		links = append(links, "symlink/secret.java")
	}
	session := connect(t, f.service, f.project)

	outside := filepath.Join(f.outside, "secret.java")
	tricks := append([]string{
		"../outside/secret.java", `..\outside\secret.java`, "src/../../outside/secret.java",
		outside, filepath.ToSlash(outside), outside[len(filepath.VolumeName(outside)):],
		`\\?\` + outside, "file:///" + filepath.ToSlash(outside), filepath.VolumeName(outside) + "secret.java",
		"../../outside/secret", "../../../outside/secret.scenario.yaml", "%2e%2e/outside/secret.java",
	}, links...)

	// Every text argument of every tool.
	probes := map[string]func(string) args{
		"list_operations":     func(v string) args { return args{"filter": v} },
		"get_operation":       func(v string) args { return args{"operation": v} },
		"list_gaps":           func(v string) args { return args{"operation": v, "reason": v, "cursor": v} },
		"search_symbols":      func(v string) args { return args{"query": v} },
		"get_source":          func(v string) args { return args{"path": v} },
		"list_scenarios":      func(v string) args { return args{"cursor": v} },
		"get_scenario":        func(v string) args { return args{"scenario_id": v} },
		"submit_trace":        func(v string) args { return args{"trace": args{"path": v}, "model": v} },
		"validate_scenario":   func(v string) args { return args{"scenario_id": v} },
		"save_scenario_draft": func(v string) args { return args{"yaml": "schema: apiwitness.scenario/v1\nid: " + v + "\n"} },
		"request_run":         func(v string) args { return args{"scenario_id": v, "environment": v} },
		"get_run":             func(v string) args { return args{"run_id": v} },
		"export_postman":      func(v string) args { return args{"scenario_id": v, "environment": v} },
		"compare_contract":    func(v string) args { return args{"path": v, "base_path": v, "strip_base_path": v} },
	}
	for _, trick := range tricks {
		for tool, probe := range probes {
			for _, a := range []args{probe(trick), {"project_id": trick}, {"root": trick}} {
				if _, text := call(t, session, tool, a); strings.Contains(text, canary) {
					t.Fatalf("%s %v read outside the project: %s", tool, a, text)
				}
			}
		}
		res, text := call(t, session, "get_source", args{"path": trick})
		if !res.IsError {
			t.Errorf("get_source accepted %q: %s", trick, text)
		}
		res, text = call(t, session, "get_scenario", args{"scenario_id": trick, "draft": true})
		if !res.IsError {
			t.Errorf("get_scenario accepted %q: %s", trick, text)
		}
	}
	// No tool accepts another project or root (CL-6).
	for _, extra := range []string{"project_id", "project", "root"} {
		res, text := call(t, session, "get_project", args{extra: f.outside})
		if failure := structured[app.Error](t, res); failure.Code != app.CodeInvalidInput {
			t.Errorf("%s was accepted: %s", extra, text)
		}
	}
}
