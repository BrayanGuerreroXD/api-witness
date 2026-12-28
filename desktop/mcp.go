package main

import (
	"context"
	"io"
	"os"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/app/core"
	"github.com/BrayanGuerreroXD/api-witness/internal/cli"
)

// mcpArgument is the first argument that makes this program the MCP server of
// a project instead of a window.
const mcpArgument = "mcp"

// serveMCP runs the mcp command of the command line over the given streams and
// returns the exit code. It opens no window and starts nothing of WebView2.
func serveMCP(args []string, in io.Reader, out, errOut io.Writer) int {
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	return cli.Run(context.Background(), cli.Options{
		Open: openCore, In: in, Out: out, Err: errOut, Getenv: os.Getenv, Dir: dir,
	}, args)
}

// openCore returns the application service over the data of the current user.
func openCore(options cli.OpenOptions) (app.Service, func() error, error) {
	service, err := core.NewDefault(options.ScenariosDir)
	if err != nil {
		return nil, nil, err
	}
	return service, service.Close, nil
}
