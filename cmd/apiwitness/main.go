// Command apiwitness is the command line and MCP entry point.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/cli"
	"golang.org/x/term"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: find the current folder:", err)
		os.Exit(cli.ExitInternal)
	}
	os.Exit(cli.Run(context.Background(), cli.Options{
		Open:        open,
		In:          os.Stdin,
		Out:         os.Stdout,
		Err:         os.Stderr,
		Interactive: term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd())),
		Getenv:      os.Getenv,
		Dir:         dir,
	}, os.Args[1:]))
}

// open will return the application service once it exists.
func open(cli.OpenOptions) (app.Service, func() error, error) {
	return nil, nil, app.Error{
		Code:    app.CodeNotImplemented,
		Message: "the application service is not available yet",
		Hint:    "use a version of ApiWitness that includes it",
	}
}
