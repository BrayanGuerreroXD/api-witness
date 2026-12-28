// Command check runs every repository check and reports one line per check.
// Run it from anywhere inside the repository with
// go run ./internal/devtools/check.
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	ok, err := run(ctx)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	if err != nil || !ok {
		os.Exit(1)
	}
}

func run(ctx context.Context) (bool, error) {
	out, err := execCommand(ctx, ".", "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return false, fmt.Errorf("find repository root: %w: %s", err, out)
	}
	root := strings.TrimSpace(string(out))
	return runChecks(ctx, buildChecks(root, execCommand), os.Stdout), nil
}

// execCommand runs a program in dir with cgo disabled and returns its combined
// output. The program is resolved through PATH, which on Windows also finds
// .cmd shims such as pnpm.cmd.
func execCommand(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	cmd.WaitDelay = 5 * time.Second
	return cmd.CombinedOutput()
}
