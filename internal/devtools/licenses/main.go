// Command licenses checks the licences of everything the shipped binaries
// link and can write THIRD_PARTY_NOTICES. Run it from the repository root
// with go run ./internal/devtools/licenses.
//
// It fails for a dependency whose licence is not allowed or cannot be
// classified, unless exceptions.json lists it with a reason.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
)

// dependency is one third-party component that ends up in a release.
type dependency struct {
	name     string
	version  string
	licences []string // identifiers found, empty when unclassified
	texts    []string // licence and notice file contents
}

type options struct {
	root      string
	notices   string
	platforms []string
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:], os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func parseOptions(args []string, output io.Writer) (options, error) {
	var opts options
	var platforms string
	flags := flag.NewFlagSet("licenses", flag.ContinueOnError)
	flags.SetOutput(output)
	flags.StringVar(&opts.root, "root", ".", "repository root")
	flags.StringVar(&opts.notices, "notices", "", "write third-party notices to `FILE`")
	flags.StringVar(&platforms, "platforms", "windows/amd64", "comma separated GOOS/GOARCH release targets")
	if err := flags.Parse(args); err != nil {
		return options{}, fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() > 0 {
		return options{}, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	opts.platforms = strings.Split(platforms, ",")
	return opts, nil
}

func run(ctx context.Context, args []string, stdout io.Writer) error {
	opts, err := parseOptions(args, stdout)
	if err != nil {
		return err
	}
	allowed, err := loadExceptions(filepath.Join(opts.root, "internal", "devtools", "licenses", "exceptions.json"))
	if err != nil {
		return err
	}
	deps, err := goDependencies(ctx, opts.root, opts.platforms)
	if err != nil {
		return err
	}
	frontend, err := frontendDependencies(filepath.Join(opts.root, "desktop", "frontend"))
	if err != nil {
		return err
	}
	deps = append(deps, frontend...)

	if failed := report(deps, allowed, stdout); failed > 0 {
		return fmt.Errorf("%d dependencies have a licence that is not allowed", failed)
	}
	if opts.notices != "" {
		if err := os.WriteFile(opts.notices, renderNotices(deps), 0o600); err != nil {
			return fmt.Errorf("write notices: %w", err)
		}
	}
	return nil
}

// report writes one line per dependency that fails or is excepted, then a
// summary. It returns the number of failures.
func report(deps []dependency, exceptions map[string]string, w io.Writer) int {
	failed := 0
	for _, dep := range deps {
		if acceptable(dep.licences) {
			continue
		}
		found := strings.Join(dep.licences, ", ")
		if found == "" {
			found = "unclassified"
		}
		if reason, ok := exceptions[dep.name]; ok {
			fmt.Fprintf(w, "excepted %s %s (%s): %s\n", dep.name, dep.version, found, reason)
			continue
		}
		fmt.Fprintf(w, "DENIED %s %s: %s\n", dep.name, dep.version, found)
		failed++
	}
	for name := range exceptions {
		if !slices.ContainsFunc(deps, func(d dependency) bool { return d.name == name }) {
			fmt.Fprintf(w, "unused exception: %s\n", name)
		}
	}
	fmt.Fprintf(w, "checked %d dependencies, %d denied\n", len(deps), failed)
	return failed
}
