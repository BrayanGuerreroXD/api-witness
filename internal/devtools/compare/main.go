// Command compare runs the published comparison of AC-PR-3: an agent writing
// the tests of an endpoint alone, against the same agent with ApiWitness. It
// scores both by program against a truth written by hand.
//
//	go run ./internal/devtools/compare -agent fake
//	go run ./internal/devtools/compare -agent claude -repos <folder of the clones>
//
// A real run uses a claude.ai subscription only; see auth.go.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
)

// options are the settings of one invocation.
type options struct {
	agent  string // "claude" or "fake"
	claude string // the Claude Code program
	model  string
	truth  string
	repos  string
	out    string // raw outputs
	report string
	reps   int
	limit  int // pairs to run in this invocation, 0 for all
	verify bool
}

const defaultModel = "claude-sonnet-5-6"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	start := run
	if os.Getenv(fakeVariable) != "" {
		start = runFake
	}
	err := start(ctx, os.Args[1:], os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "compare:", err)
		os.Exit(1)
	}
}

func parse(args []string, out io.Writer) (options, error) {
	var o options
	flags := flag.NewFlagSet("compare", flag.ContinueOnError)
	flags.SetOutput(out)
	flags.StringVar(&o.agent, "agent", "", "claude or fake (required)")
	flags.StringVar(&o.claude, "claude", "claude", "the Claude Code program")
	flags.StringVar(&o.model, "model", defaultModel, "the model of both arms")
	flags.StringVar(&o.truth, "truth", filepath.Join("comparison", "truth"), "folder of the truth files")
	flags.StringVar(&o.repos, "repos", "", "folder that holds the pinned clones")
	flags.StringVar(&o.out, "out", "", "folder of the raw outputs (default: comparison/raw; a new temporary folder for fake)")
	flags.StringVar(&o.report, "report", "", "file whose results section is written")
	flags.IntVar(&o.reps, "reps", 1, "repetitions of each endpoint and arm")
	flags.IntVar(&o.limit, "limit", 0, "run at most this many pairs now; 0 runs all that are left")
	flags.BoolVar(&o.verify, "verify", false, "only check the citations of the truth against the clones")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	switch {
	case o.verify && o.repos == "":
		return o, errors.New("-verify needs -repos")
	case o.verify:
	case o.agent != "claude" && o.agent != "fake":
		return o, errors.New("-agent must be claude or fake")
	case o.agent == "claude" && o.repos == "":
		return o, errors.New("-repos is required: the folder that holds the clones")
	case o.reps < 1:
		return o, errors.New("-reps must be at least 1")
	}
	return o, nil
}

func run(ctx context.Context, args []string, out io.Writer) error {
	o, err := parse(args, out)
	if err != nil {
		return err
	}
	truths, err := loadTruths(o.truth)
	if err != nil {
		return err
	}
	if o.verify {
		return verify(truths, o.repos, out)
	}
	work, err := os.MkdirTemp("", "compare-")
	if err != nil {
		return fmt.Errorf("create the working folder: %w", err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	if o.agent == "fake" {
		// Nothing a fake agent says may reach the published files.
		if o.out == "" {
			if o.out, err = os.MkdirTemp("", "compare-fake-raw-"); err != nil {
				return fmt.Errorf("create the folder of the raw outputs: %w", err)
			}
		}
		if o.report == "" {
			o.report = filepath.Join(o.out, "results.md")
		}
		if o.repos == "" {
			if o.repos, err = standIns(work, truths); err != nil {
				return err
			}
		}
	}
	if o.out == "" {
		o.out = filepath.Join("comparison", "raw")
	}
	if o.report == "" {
		o.report = filepath.Join("comparison", "README.md")
	}
	stopped := campaign(ctx, o, work, truths, out)
	if err := writeReport(o, truths); err != nil {
		return errors.Join(stopped, err)
	}
	_, err = fmt.Fprintf(out, "raw outputs: %s\nresults: %s\n", o.out, o.report)
	return errors.Join(stopped, err)
}
