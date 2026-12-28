package docs

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
)

var (
	// An argument such as -modfile=tools/go.mod, which PowerShell cuts at the
	// dot unless it is quoted.
	dotted = regexp.MustCompile(`(?:^|\s)-{1,2}[\w-]+=[^\s"']*\.`)
	pinned = regexp.MustCompile(`^[\w.-]+/[\w./-]+@[0-9a-f]{40}$`)
)

type workflowRun struct {
	Run struct {
		Shell string `yaml:"shell"`
	} `yaml:"run"`
}

type workflow struct {
	Defaults workflowRun `yaml:"defaults"`
	Jobs     map[string]struct {
		RunsOn   string      `yaml:"runs-on"`
		Defaults workflowRun `yaml:"defaults"`
		Steps    []struct {
			Run   string `yaml:"run"`
			Shell string `yaml:"shell"`
			Uses  string `yaml:"uses"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

// problems returns what a workflow does that has broken a run, or may change
// under it.
func problems(t *testing.T, data []byte) []string {
	t.Helper()
	var w workflow
	if err := yaml.Unmarshal(data, &w); err != nil {
		t.Fatal(err)
	}
	var out []string
	for name, job := range w.Jobs {
		for _, step := range job.Steps {
			if step.Uses != "" && !pinned.MatchString(step.Uses) {
				out = append(out, name+": "+step.Uses+" is not pinned to a commit")
			}
			shell := step.Shell
			for _, fallback := range []string{job.Defaults.Run.Shell, w.Defaults.Run.Shell} {
				if shell == "" {
					shell = fallback
				}
			}
			// Without a shell, a runner that is or may be Windows uses PowerShell.
			powershell := strings.HasPrefix(shell, "pwsh") || strings.HasPrefix(shell, "powershell") ||
				(shell == "" && !strings.HasPrefix(job.RunsOn, "ubuntu"))
			if powershell && dotted.MatchString(step.Run) {
				out = append(out, name+": PowerShell would cut an argument of: "+step.Run)
			}
		}
	}
	if len(w.Jobs) == 0 {
		out = append(out, "there is no job")
	}
	return out
}

func TestTheWorkflowsPinTheirActionsAndSurviveTheShell(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root, ".github", "workflows", "*.yml"))
	if err != nil || len(files) != 1 {
		t.Fatalf("want the one workflow, found %v %v", files, err)
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems(t, data) {
		t.Error(p)
	}
}

func TestTheWorkflowCheckSeesBothFaults(t *testing.T) {
	bad := "jobs:\n  a:\n    runs-on: ${{ matrix.os }}\n    steps:\n      - uses: actions/checkout@v7\n" +
		"      - run: go tool -modfile=tools/go.mod x\n"
	if got := problems(t, []byte(bad)); len(got) != 2 {
		t.Errorf("problems: %q", got)
	}
	good := "defaults: {run: {shell: bash}}\njobs:\n  a:\n    runs-on: windows-2025\n    steps:\n" +
		"      - run: go tool -modfile=tools/go.mod x\n      - shell: pwsh\n        run: go tool \"-modfile=tools/go.mod\"\n"
	if got := problems(t, []byte(good)); len(got) != 0 {
		t.Errorf("problems: %q", got)
	}
}
