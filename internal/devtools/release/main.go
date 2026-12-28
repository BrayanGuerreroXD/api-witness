// Command release builds a release of ApiWitness into dist/: for Windows both
// binaries, a portable zip and optionally the installer, for Linux an archive of
// the command line, and SHA256SUMS. Run it from the repository root:
//
//	go run ./internal/devtools/release -version 0.1.0
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
)

type options struct {
	version    string
	nsis       string
	allowDirty bool
}

// command is one program to run.
type command struct {
	dir  string
	env  []string // added to the environment of this process
	name string
	args []string
}

// runner runs a command and returns its standard output.
type runner func(ctx context.Context, c command) ([]byte, error)

// versionPattern is a semantic version without build metadata. Each number
// fits the 16 bits of a Windows version resource.
var versionPattern = regexp.MustCompile(`^(\d{1,4})\.(\d{1,4})\.(\d{1,4})(-[0-9A-Za-z.-]+)?$`)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:], os.Stderr, execute)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func parseOptions(args []string, output io.Writer) (options, error) {
	var opts options
	flags := flag.NewFlagSet("release", flag.ContinueOnError)
	flags.SetOutput(output)
	flags.StringVar(&opts.version, "version", "0.0.0-dev", "semantic `version` of the release")
	flags.StringVar(&opts.nsis, "nsis", "", "also build the installer with this `makensis`")
	flags.BoolVar(&opts.allowDirty, "allow-dirty", false, "build although the tree has uncommitted changes")
	if err := flags.Parse(args); err != nil {
		return options{}, fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() > 0 {
		return options{}, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if !versionPattern.MatchString(opts.version) {
		return options{}, fmt.Errorf("version %q is not like 1.2.3 or 1.2.3-rc.1", opts.version)
	}
	return opts, nil
}

func run(ctx context.Context, args []string, log io.Writer, do runner) error {
	opts, err := parseOptions(args, log)
	if err != nil {
		return err
	}
	return (&release{opts: opts, do: do, log: log}).build(ctx)
}

// execute runs a command, passing its error output through.
func execute(ctx context.Context, c command) ([]byte, error) {
	cmd := exec.CommandContext(ctx, c.name, c.args...)
	cmd.Dir = c.dir
	cmd.Env = append(os.Environ(), c.env...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		// Some tools report on standard output.
		_, _ = os.Stderr.Write(out)
	}
	return out, err
}
