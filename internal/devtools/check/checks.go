package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// commandFunc runs a program in a directory and returns its combined output.
type commandFunc func(ctx context.Context, dir, name string, args ...string) ([]byte, error)

// gofmtBatch keeps the gofmt command line under the Windows length limit.
const gofmtBatch = 100

// buildChecks returns the checks for the repository at root. Frontend checks
// are included only once its dependencies are installed.
func buildChecks(root string, command commandFunc) []check {
	step := func(dir, name string, args ...string) check {
		return check{
			name: name + " " + strings.Join(args, " "),
			run: func(ctx context.Context) ([]byte, error) {
				return command(ctx, dir, name, args...)
			},
		}
	}

	checks := []check{
		{name: "gofmt", run: func(ctx context.Context) ([]byte, error) {
			return gofmt(ctx, root, command)
		}},
		step(root, "go", "vet", "./..."),
		step(root, "go", "build", "./..."),
		step(root, "go", "test", "./..."),
	}

	frontend := filepath.Join(root, "desktop", "frontend")
	if info, err := os.Stat(filepath.Join(frontend, "node_modules")); err == nil && info.IsDir() {
		for _, script := range []string{"lint", "typecheck", "test"} {
			checks = append(checks, step(frontend, "pnpm", "run", script))
		}
	}
	return checks
}

// gofmt fails when any tracked or untracked Go file is not formatted.
func gofmt(ctx context.Context, root string, command commandFunc) ([]byte, error) {
	list, err := command(ctx, root, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.go")
	if err != nil {
		return list, fmt.Errorf("list go files: %w", err)
	}

	var files []string
	for _, file := range strings.Split(string(list), "\x00") {
		if file == "" || excluded(file) {
			continue
		}
		// A file deleted but not yet staged is still listed by git.
		if _, err := os.Stat(filepath.Join(root, file)); errors.Is(err, os.ErrNotExist) {
			continue
		}
		files = append(files, file)
	}

	var report []byte
	for batch := range slices.Chunk(files, gofmtBatch) {
		out, err := command(ctx, root, "gofmt", append([]string{"-l"}, batch...)...)
		report = append(report, out...)
		if err != nil {
			return report, fmt.Errorf("run gofmt: %w", err)
		}
	}
	if len(report) > 0 {
		return report, errors.New("files are not formatted")
	}
	return nil, nil
}

// excluded reports whether a slash-separated path lies in a directory that is
// not part of this checkout's own sources.
func excluded(path string) bool {
	parts := strings.Split(path, "/")
	return slices.Contains(parts, "node_modules") || slices.Contains(parts, ".worktrees")
}
