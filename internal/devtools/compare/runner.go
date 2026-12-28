package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/agents"
)

const runTimeout = 8 * time.Minute

// record is the raw output of one run, as it is kept.
type record struct {
	Endpoint string            `json:"endpoint"`
	Arm      string            `json:"arm"`
	Rep      int               `json:"rep"`
	First    bool              `json:"ran_first_of_pair"`
	Agent    string            `json:"agent"`
	Model    string            `json:"model"`
	Version  string            `json:"claude_code_version"`
	Commit   string            `json:"apiwitness_commit"`
	Truth    string            `json:"truth_sha256"`
	Task     string            `json:"task_sha256"`
	Status   string            `json:"status"` // ok, no_answer or invalid
	Problem  string            `json:"problem,omitempty"`
	Cost     float64           `json:"estimated_usage_usd"`
	Seconds  float64           `json:"seconds"`
	Turns    int               `json:"turns"`
	Tools    map[string]int    `json:"tool_calls"`
	Answer   string            `json:"answer"`
	Lines    []json.RawMessage `json:"lines"`
}

func recordName(endpoint, arm string, rep int) string {
	return fmt.Sprintf("%s--%s--%d.json", endpoint, arm, rep)
}

func loadRecords(dir string) (map[string]record, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*--*--*.json"))
	if err != nil {
		return nil, fmt.Errorf("list the raw outputs: %w", err)
	}
	out := map[string]record{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("read a raw output: %w", err)
		}
		var r record
		if err := json.Unmarshal(data, &r); err != nil {
			return nil, fmt.Errorf("read %s: %w", file, err)
		}
		out[filepath.Base(file)] = r
	}
	return out, nil
}

// pair is the two runs of one endpoint and repetition, in the order they run.
type pair struct {
	truth truth
	rep   int
	arms  [2]string
}

// plan alternates which arm goes first, by endpoint and by repetition. All
// endpoints are covered once before any is repeated, so that stopping early
// leaves a balanced part.
func plan(truths []truth, reps int) []pair {
	var out []pair
	for rep := 1; rep <= reps; rep++ {
		for i, t := range truths {
			arms := [2]string{armAlone, armWith}
			if (i+rep)%2 == 0 {
				arms = [2]string{armWith, armAlone}
			}
			out = append(out, pair{t, rep, arms})
		}
	}
	return out
}

type runner struct {
	o       options
	work    string
	commit  string
	gate    *gate
	servers map[string]server
	redact  *redactor
}

func prepare(ctx context.Context, o options, work string, truths []truth) (*runner, error) {
	if err := checkClones(truths, o.repos); err != nil {
		return nil, err
	}
	repos, err := filepath.Abs(o.repos)
	if err != nil {
		return nil, fmt.Errorf("resolve the folder of the clones: %w", err)
	}
	o.repos = repos
	r := &runner{o: o, work: work, commit: "unknown", servers: map[string]server{}}
	var folders []string
	known := map[string]string{work: "<work>", repos: "<repos>"}
	for _, t := range truths {
		folder := filepath.Join(repos, t.Repository)
		folders, known[folder] = append(folders, folder), "<repo>"
	}
	r.redact = newRedactor(known)
	if o.agent == "claude" {
		if r.o.claude, err = program(o.claude); err != nil {
			return nil, err
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("find the home folder: %w", err)
		}
		r.gate = &gate{program: r.o.claude, env: childEnv(), files: settingsFiles(home, folders), status: authStatus}
		// Refuse before spending any time on the analysis.
		if err := r.gate.check(ctx); err != nil {
			return nil, err
		}
	}
	if out, err := exec.CommandContext(ctx, "git", "rev-parse", "HEAD").Output(); err == nil {
		r.commit = strings.TrimSpace(string(out))
	}
	return r, r.analyse(ctx, truths)
}

// program finds Claude Code; a script would be started through a shell.
func program(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("find Claude Code: %w", err)
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".cmd", ".bat", ".ps1":
		return "", fmt.Errorf("%s is a script; give the program itself with -claude", path)
	}
	return path, nil
}

// analyse builds ApiWitness and analyses each clone into a private home.
func (r *runner) analyse(ctx context.Context, truths []truth) error {
	exe := filepath.Join(r.work, "apiwitness")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	module, ok := debug.ReadBuildInfo()
	if !ok {
		return errors.New("build apiwitness: the path of the module is not known")
	}
	build := exec.CommandContext(ctx, "go", "build", "-p", "4", "-o", exe, module.Main.Path+"/cmd/apiwitness") //nolint:gosec // the path of this module
	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("build apiwitness: %w: %s", err, out)
	}
	home := filepath.Join(r.work, "home")
	for _, t := range truths {
		if _, done := r.servers[t.Repository]; done {
			continue
		}
		cmd := exec.CommandContext(ctx, exe, "analyze", filepath.Join(r.o.repos, t.Repository), "--json")
		cmd.Env = append(os.Environ(), "APIWITNESS_HOME="+home, "GOMEMLIMIT=4GiB")
		out, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("analyse %s: %w", t.Repository, err)
		}
		var view struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := json.Unmarshal(out, &view); err != nil || view.Data.ID == "" {
			return fmt.Errorf("analyse %s: no project id in the answer", t.Repository)
		}
		r.servers[t.Repository] = server{program: exe, project: view.Data.ID, home: home}
	}
	return nil
}

// campaign runs the pairs that have no raw output yet, within the limits.
func campaign(ctx context.Context, o options, work string, truths []truth, out io.Writer) error {
	if err := os.MkdirAll(o.out, 0o750); err != nil {
		return fmt.Errorf("create the folder of the raw outputs: %w", err)
	}
	r, err := prepare(ctx, o, work, truths)
	if err != nil {
		return err
	}
	ran := 0
	for _, p := range plan(truths, o.reps) {
		records, err := loadRecords(o.out)
		if err != nil {
			return err
		}
		var todo []int
		for i, arm := range p.arms {
			if _, done := records[recordName(p.truth.ID, arm, p.rep)]; !done {
				todo = append(todo, i)
			}
		}
		if len(todo) == 0 {
			continue
		}
		if o.limit > 0 && ran >= o.limit {
			break
		}
		spent := 0.0
		for _, have := range records {
			spent += have.Cost
		}
		// A pair is started only when both of its runs fit.
		if spent+float64(len(todo))*estimatedRun > estimatedTotal {
			_, err := fmt.Fprintf(out, "stopping: %.2f USD of estimated usage so far, %.2f is the limit\n", spent, estimatedTotal)
			return err
		}
		ran++
		for _, i := range todo {
			if err := r.one(ctx, p, i, out); err != nil {
				return err
			}
		}
	}
	return nil
}

// one runs one arm and keeps its output. Nothing is kept when the run says
// nothing about the arm: not started, not on a subscription, or out of usage.
func (r *runner) one(ctx context.Context, p pair, i int, out io.Writer) error {
	arm := p.arms[i]
	if r.gate != nil {
		if err := r.gate.check(ctx); err != nil {
			return err
		}
	}
	repo := filepath.Join(r.o.repos, p.truth.Repository)
	cmd, err := command(r.o, r.work, repo, p.truth, arm, r.servers[p.truth.Repository])
	if err != nil {
		return err
	}
	tr := &transcript{arm: arm, repo: repo, tools: map[string]int{}, pending: map[string]string{}}
	timed, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	start := time.Now()
	output, runErr := agents.Run(timed, cmd, tr.read)
	seconds := time.Since(start).Seconds()
	switch {
	case errors.Is(runErr, errStop):
		return runErr
	case ctx.Err() != nil:
		return fmt.Errorf("interrupted: %w", ctx.Err())
	case !tr.initSeen:
		if usageEnd.MatchString(output.Stderr) {
			return fmt.Errorf("%w: the usage limit of the subscription was reached", errStop)
		}
		return fmt.Errorf("the agent did not start: %w: %s", runErr, r.redact.apply([]byte(output.Stderr)))
	}
	rec := record{
		Endpoint: p.truth.ID, Arm: arm, Rep: p.rep, First: i == 0, Agent: r.o.agent, Model: tr.model,
		Version: tr.version, Commit: r.commit, Truth: p.truth.hash, Task: digest(cmd.Stdin),
		Status: "ok", Problem: tr.problem, Cost: tr.cost, Seconds: seconds, Turns: tr.turns,
		Tools: tr.tools, Answer: tr.answer, Lines: tr.lines,
	}
	if !tr.hasCost {
		rec.Cost = estimatedRun // unknown usage counts as the most a run may take
	}
	_, parseErr := parseAnswer(tr.answer)
	switch {
	case len(tr.escapes) > 0:
		rec.Status, rec.Problem = "invalid", strings.Join(tr.escapes, "; ")
	case timed.Err() != nil:
		rec.Status, rec.Problem = "no_answer", "the run took too long"
	case tr.problem != "" || !tr.done:
		rec.Status = "no_answer"
	case parseErr != nil:
		rec.Status, rec.Problem = "no_answer", parseErr.Error()
	}
	data, err := json.MarshalIndent(rec, "", " ")
	if err != nil {
		return fmt.Errorf("encode a raw output: %w", err)
	}
	name := recordName(p.truth.ID, arm, p.rep)
	if err := os.WriteFile(filepath.Join(r.o.out, name), append(r.redact.apply(data), '\n'), 0o600); err != nil {
		return fmt.Errorf("keep a raw output: %w", err)
	}
	_, err = fmt.Fprintf(out, "%s %s #%d: %s, %.4f USD estimated usage, %.0f s\n",
		p.truth.ID, arm, p.rep, rec.Status, rec.Cost, seconds)
	return err
}
