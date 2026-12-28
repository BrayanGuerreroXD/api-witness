// Package cli builds the command tree of the apiwitness binary. Every command
// reaches the product through app.Service.
package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/version"
	"github.com/spf13/cobra"
)

// OpenOptions is what the global flags tell the service.
type OpenOptions struct {
	// ScenariosDir is the --scenarios-dir folder, absolute, or empty.
	ScenariosDir string
}

// Options is what the command tree needs from the process.
type Options struct {
	// Open returns the service and the function that releases it. It is
	// called only by commands that need the service.
	Open func(OpenOptions) (app.Service, func() error, error)
	In   io.Reader
	Out  io.Writer // results only
	Err  io.Writer // progress, questions and errors
	// Interactive says that a person can answer questions on a terminal.
	Interactive bool
	Getenv      func(string) string
	// Dir is the current folder. Relative paths start here.
	Dir string
	// Signals delivers interrupts during a run; nil listens to the process.
	Signals <-chan os.Signal
}

// session is the state shared by the commands of one invocation.
type session struct {
	opts         Options
	json         bool
	project      string
	scenariosDir string
	started      bool // a command body ran, so later errors are not usage errors
	service      app.Service
	release      func() error
}

// NewRoot returns the root command. Errors are returned by Execute and not
// printed; use Run to execute and report in one call.
func NewRoot(opts Options) *cobra.Command {
	root, _ := newTree(opts)
	return root
}

// Run executes the command line, reports a failure on opts.Err and returns the
// exit code.
func Run(ctx context.Context, opts Options, args []string) int {
	root, s := newTree(opts)
	root.SetArgs(args)
	err := root.ExecuteContext(ctx)
	if err == nil {
		return ExitOK
	}
	var status exitStatus
	if errors.As(err, &status) {
		return status.code
	}
	failure, code := describe(err, s.started)
	s.printError(failure, s.json || jsonRequested(args))
	return code
}

// jsonRequested covers failures that happen before the flags are read.
func jsonRequested(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if arg == "--json" || arg == "--json=true" {
			return true
		}
	}
	return false
}

func newTree(opts Options) (*cobra.Command, *session) {
	if opts.Getenv == nil {
		opts.Getenv = func(string) string { return "" }
	}
	if opts.In == nil {
		opts.In = bytes.NewReader(nil)
	}
	if opts.Out == nil {
		opts.Out = io.Discard
	}
	if opts.Err == nil {
		opts.Err = io.Discard
	}
	s := &session{opts: opts}
	root := &cobra.Command{
		Use:   "apiwitness",
		Short: "Evidence-backed API scenarios from source code",
		Example: `  apiwitness analyze .
  apiwitness ops --filter users`,
		Version:           fmt.Sprintf("%s (commit %s)", version.Version, version.Commit),
		Args:              cobra.NoArgs,
		SilenceErrors:     true,
		SilenceUsage:      true,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
		RunE:              func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	root.SetOut(opts.Out)
	root.SetErr(opts.Err)
	flags := root.PersistentFlags()
	flags.StringVar(&s.project, "project", "", "project id or path (default: the project of the current folder)")
	flags.BoolVar(&s.json, "json", false, "print JSON")
	flags.StringVar(&s.scenariosDir, "scenarios-dir", "", "folder of the scenario files for this command")
	root.AddCommand(
		s.analyzeCommand(), s.opsCommand(), s.showCommand(), s.gapsCommand(),
		s.scenarioCommand(), s.runCommand(), s.exportCommand(),
		s.contractCommand(),
		s.configCommand(), s.envCommand(), s.doctorCommand(),
		s.mcpCommand(), s.draftsCommand(), s.approvalsCommand(),
		s.agentsCommand(), s.investigateCommand(), s.traceCommand(),
	)
	return root, s
}

// body wraps the work of a command: it marks the command as started and
// releases the service afterwards.
func (s *session) body(work func(ctx context.Context, args []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) (err error) {
		s.started = true
		defer func() {
			if s.release == nil {
				return
			}
			if closeErr := s.release(); closeErr != nil && err == nil {
				err = fmt.Errorf("close: %w", closeErr)
			}
			s.release, s.service = nil, nil
		}()
		ctx := cmd.Context()
		if ctx == nil {
			ctx = context.Background()
		}
		return work(ctx, args)
	}
}

// group is a command that only holds subcommands.
func group(use, short, example string, commands ...*cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:     use,
		Short:   short,
		Example: strings.TrimRight(example, "\n"),
		Args:    cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(commands...)
	return cmd
}
