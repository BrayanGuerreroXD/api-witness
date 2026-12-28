// Command apiwitness is the command line and MCP entry point.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/app/core"
	"github.com/BrayanGuerreroXD/api-witness/internal/cli"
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

// open returns the application service over the data of the current user.
func open(options cli.OpenOptions) (app.Service, func() error, error) {
	service, err := core.NewDefault(options.ScenariosDir)
	if err != nil {
		return nil, nil, err
	}
	return service, service.Close, nil
}
